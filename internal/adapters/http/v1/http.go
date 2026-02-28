package v1

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/http/httputils"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/http/middleware"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/http/token"
	v1admin "github.com/horiondreher/go-web-api-boilerplate/internal/adapters/http/v1/admin"
	v1owner "github.com/horiondreher/go-web-api-boilerplate/internal/adapters/http/v1/owner"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/ports"
	"github.com/horiondreher/go-web-api-boilerplate/internal/utils"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog/log"
)

var validate *validator.Validate

func setupValidator() {
	validate = validator.New(validator.WithRequiredStructEnabled())
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]

		if name == "-" {
			return ""
		}
		return name
	})
}

type HTTPAdapter struct {
	userService ports.ApplicationService

	config *utils.Config
	router *chi.Mux
	server *http.Server

	tokenMaker *token.JWTMaker
}

func NewHTTPAdapter(userService ports.ApplicationService) (*HTTPAdapter, error) {
	httpAdapter := &HTTPAdapter{
		userService: userService,
		config:      utils.GetConfig(),
	}

	setupValidator()

	err := httpAdapter.setupTokenMaker()
	if err != nil {
		log.Err(err).Msg("error setting up server")
		return nil, err
	}

	httpAdapter.setupRouter()
	httpAdapter.setupServer()

	return httpAdapter, nil
}

func (adapter *HTTPAdapter) Start() error {
	log.Info().Str("address", adapter.server.Addr).Msg("starting server")

	_ = chi.Walk(adapter.router, adapter.printRoutes)

	return adapter.server.ListenAndServe()
}

func (adapter *HTTPAdapter) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := adapter.server.Shutdown(ctx); err != nil {
		log.Err(err).Msg("error shutting down server")
	}
}

func (adapter *HTTPAdapter) setupRouter() {
	router := chi.NewRouter()

	router.Use(chiMiddleware.Recoverer)
	router.Use(chiMiddleware.RedirectSlashes)

	router.NotFound(notFoundResponse)
	router.MethodNotAllowed(methodNotAllowedResponse)

	v1Router := chi.NewRouter()
	v1Router.Use(middleware.RequestID)
	v1Router.Use(middleware.Logger)

	adminWrap := func(handler v1admin.HandlerFunc) http.HandlerFunc {
		return adapter.handlerWrapper(HandlerWrapper(handler))
	}

	ownerWrap := func(handler v1owner.HandlerFunc) http.HandlerFunc {
		return adapter.handlerWrapper(HandlerWrapper(handler))
	}

	adminRouter := chi.NewRouter()
	v1admin.RegisterRoutes(adminRouter, adminWrap, v1admin.Handlers{
		CreateMerchant:     adapter.createMerchant,
		CreateBranch:       adapter.createBranch,
		CreateCategory:     adapter.createCategory,
		ListCategories:     adapter.listCategories,
		UpdateCategory:     adapter.updateCategory,
		DeleteCategory:     adapter.deleteCategory,
		CreateArea:         adapter.createArea,
		ListAreas:          adapter.listAreas,
		CreateZone:         adapter.createZone,
		AssignServiceZones: adapter.assignBranchServiceZones,
		CreateDeliveryArea: adapter.createDeliveryArea,
		CreateVATRule:      adapter.createVATRule,
		CreateSubscription: adapter.createSubscription,
	})
	v1Router.Mount("/admin", adminRouter)

	ownerRouter := chi.NewRouter()
	v1owner.RegisterPublicRoutes(ownerRouter, ownerWrap, v1owner.Handlers{
		CreateCartItem:            adapter.createCartItem,
		ListAreas:                 adapter.listAreas,
		SetSessionArea:            adapter.setSessionArea,
		CheckDeliveryAvailability: adapter.checkDeliveryAvailability,
		ListDeliveryAreas:         adapter.listDeliveryAreas,
		CreateOrder:               adapter.createOrder,
	})

	ownerRouter.Group(func(r chi.Router) {
		r.Use(middleware.Authentication(adapter.tokenMaker))
		r.Use(adapter.merchantClaimsGuard)

		v1owner.RegisterRoutes(r, ownerWrap, v1owner.Handlers{
			CreateProduct:             adapter.createProduct,
			ListProducts:              adapter.listProducts,
			CreateDiscount:            adapter.createDiscount,
			CreateProductAddon:        adapter.createProductAddon,
			UpsertInventoryForProduct: adapter.upsertInventoryForProduct,
			UpdateOrderStatus:         adapter.updateOrderStatus,
			CreatePaymentMethod:       adapter.createPaymentMethod,
			ListPaymentMethods:        adapter.listPaymentMethods,
			PayOrder:                  adapter.payOrder,
		})
	})
	v1Router.Mount("/owner", ownerRouter)

	v1Router.Post("/users", adapter.handlerWrapper(adapter.createUser))
	v1Router.Post("/login", adapter.handlerWrapper(adapter.loginUser))
	v1Router.Post("/renew-token", adapter.handlerWrapper(adapter.renewAccessToken))

	// private routes
	v1Router.Group(func(r chi.Router) {
		r.Use(middleware.Authentication(adapter.tokenMaker))
		r.Get("/user/{uid}", adapter.handlerWrapper(adapter.getUserByUID))
	})

	router.Mount("/api/v1", v1Router)

	adapter.router = router
}

type HandlerWrapper func(w http.ResponseWriter, r *http.Request) *domainerr.DomainError

func (adapter *HTTPAdapter) handlerWrapper(handlerFn HandlerWrapper) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if apiErr := handlerFn(w, r); apiErr != nil {
			var httpErrIntf *domainerr.DomainError
			var err *domainerr.DomainError

			requestID := middleware.GetRequestID(r.Context())

			if errors.As(apiErr, &httpErrIntf) {
				log.Info().Str("id", requestID).Str("error message", httpErrIntf.OriginalError).Msg("request error")
				err = httputils.Encode(w, r, httpErrIntf.HTTPCode, httpErrIntf.HTTPErrorBody)

			} else {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}

			if err != nil {
				log.Err(err).Msg("error encoding response")
			}
		}
	}
}

func (adapter *HTTPAdapter) printRoutes(method string, route string, handler http.Handler, middlewares ...func(http.Handler) http.Handler) error {
	log.Info().Str("method", method).Str("route", route).Msg("route registered")
	return nil
}

func (adapter *HTTPAdapter) setupTokenMaker() error {
	tokenMaker, err := token.NewJWTMaker(adapter.config.TokenSymmetricKey)
	if err != nil {
		return err
	}

	adapter.tokenMaker = tokenMaker

	return nil
}

func (adapter *HTTPAdapter) setupServer() {
	server := &http.Server{
		Addr:    adapter.config.HTTPServerAddress,
		Handler: adapter.router,
	}

	adapter.server = server
}
