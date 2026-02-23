package admin

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
)

type HandlerFunc func(w http.ResponseWriter, r *http.Request) *domainerr.DomainError

type WrapFunc func(handlerFn HandlerFunc) http.HandlerFunc

type Handlers struct {
	CreateMerchant     HandlerFunc
	CreateBranch       HandlerFunc
	CreateDeliveryArea HandlerFunc
	CreateVATRule      HandlerFunc
	CreateSubscription HandlerFunc
}

func RegisterRoutes(router chi.Router, wrap WrapFunc, handlers Handlers) {
	router.Post("/merchants", wrap(handlers.CreateMerchant))
	router.Post("/branches", wrap(handlers.CreateBranch))
	router.Post("/branches/{id}/delivery-areas", wrap(handlers.CreateDeliveryArea))
	router.Post("/vat-rules", wrap(handlers.CreateVATRule))
	router.Post("/subscriptions", wrap(handlers.CreateSubscription))
}
