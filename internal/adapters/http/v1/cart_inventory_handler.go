package v1

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/http/httperr"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/http/httputils"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/ports"
)

type UpsertInventoryRequestDto struct {
	InStock int32 `json:"in_stock" validate:"required,min=0"`
}

type UpsertInventoryResponseDto struct {
	ID         uuid.UUID `json:"id"`
	MerchantID uuid.UUID `json:"merchant_id"`
	ProductID  uuid.UUID `json:"product_id"`
	InStock    int32     `json:"in_stock"`
	Reserved   int32     `json:"reserved"`
}

func (adapter *HTTPAdapter) upsertInventoryForProduct(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	merchantCtx, merchantErr := adapter.resolveMerchantFromRequest(r)
	if merchantErr != nil {
		return merchantErr
	}

	productID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"id": "The field must be a valid uuid"}, parseErr)
	}

	reqDto, err := httputils.Decode[UpsertInventoryRequestDto](r)
	if err != nil {
		return err
	}

	validationErr := validate.Struct(reqDto)
	if validationErr != nil {
		return httperr.MatchValidationError(validationErr)
	}

	inventory, serviceErr := adapter.userService.UpsertInventoryForProduct(r.Context(), ports.NewInventory{
		MerchantID: merchantCtx.MerchantID,
		ProductID:  productID,
		InStock:    reqDto.InStock,
	})
	if serviceErr != nil {
		return serviceErr
	}

	return httputils.Encode(w, r, http.StatusOK, UpsertInventoryResponseDto{
		ID:         inventory.ID,
		MerchantID: inventory.MerchantID,
		ProductID:  inventory.ProductID,
		InStock:    inventory.InStock,
		Reserved:   inventory.Reserved,
	})
}

type CreateCartItemRequestDto struct {
	SessionID       string  `json:"session_id" validate:"required,uuid"`
	ProductID       string  `json:"product_id" validate:"required,uuid"`
	Quantity        int32   `json:"quantity" validate:"required,min=1"`
	VATPercent      float64 `json:"vat_percent" validate:"required,min=0,max=100"`
	Note            *string `json:"note"`
	PrescriptionRef *string `json:"prescription_ref"`
}

type CreateCartItemResponseDto struct {
	ID         uuid.UUID `json:"id"`
	CartID     uuid.UUID `json:"cart_id"`
	ProductID  uuid.UUID `json:"product_id"`
	Quantity   int32     `json:"quantity"`
	UnitPrice  int64     `json:"unit_price"`
	VATPercent float64   `json:"vat_percent"`
}

type DeliveryAreaResponseDto struct {
	ID       uuid.UUID              `json:"id"`
	BranchID uuid.UUID              `json:"branch_id"`
	Name     string                 `json:"name"`
	City     string                 `json:"city"`
	Zones    []DeliveryZonePointDto `json:"zones"`
}

func (adapter *HTTPAdapter) createCartItem(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	merchantCtx, merchantErr := adapter.resolveMerchantFromRequest(r)
	if merchantErr != nil {
		return merchantErr
	}

	reqDto, err := httputils.Decode[CreateCartItemRequestDto](r)
	if err != nil {
		return err
	}

	validationErr := validate.Struct(reqDto)
	if validationErr != nil {
		return httperr.MatchValidationError(validationErr)
	}

	sessionID, sessionParseErr := uuid.Parse(reqDto.SessionID)
	if sessionParseErr != nil {
		return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"session_id": "The field must be a valid uuid"}, sessionParseErr)
	}

	productID, productParseErr := uuid.Parse(reqDto.ProductID)
	if productParseErr != nil {
		return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"product_id": "The field must be a valid uuid"}, productParseErr)
	}

	note := ""
	hasNote := false
	if reqDto.Note != nil {
		note = *reqDto.Note
		hasNote = true
	}

	prescription := ""
	hasPrescription := false
	if reqDto.PrescriptionRef != nil {
		prescription = *reqDto.PrescriptionRef
		hasPrescription = true
	}

	cartItem, serviceErr := adapter.userService.CreateCartItem(r.Context(), ports.NewCartItem{
		MerchantID:      merchantCtx.MerchantID,
		SessionID:       sessionID,
		ProductID:       productID,
		Quantity:        reqDto.Quantity,
		VATPercent:      reqDto.VATPercent,
		Note:            note,
		PrescriptionRef: prescription,
		HasNote:         hasNote,
		HasPrescription: hasPrescription,
	})
	if serviceErr != nil {
		return serviceErr
	}

	return httputils.Encode(w, r, http.StatusOK, CreateCartItemResponseDto{
		ID:         cartItem.ID,
		CartID:     cartItem.CartID,
		ProductID:  cartItem.ProductID,
		Quantity:   cartItem.Quantity,
		UnitPrice:  cartItem.UnitPrice,
		VATPercent: reqDto.VATPercent,
	})
}

func (adapter *HTTPAdapter) listDeliveryAreas(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	merchantCtx, merchantErr := adapter.resolveMerchantFromRequest(r)
	if merchantErr != nil {
		return merchantErr
	}

	requestedCity := strings.TrimSpace(r.URL.Query().Get("city"))

	areas, serviceErr := adapter.userService.ListDeliveryAreas(r.Context(), merchantCtx.MerchantID)
	if serviceErr != nil {
		return serviceErr
	}

	response := make([]DeliveryAreaResponseDto, 0, len(areas))
	for _, area := range areas {
		if requestedCity != "" && !strings.EqualFold(strings.TrimSpace(area.City), requestedCity) {
			continue
		}

		zones := make([]DeliveryZonePointDto, 0)
		if err := json.Unmarshal(area.PolygonPoints, &zones); err != nil {
			return domainerr.NewDomainError(http.StatusInternalServerError, domainerr.InternalError, "invalid delivery area polygon", err)
		}

		response = append(response, DeliveryAreaResponseDto{
			ID:       area.ID,
			BranchID: area.BranchID,
			Name:     area.Name,
			City:     area.City,
			Zones:    zones,
		})
	}

	return httputils.Encode(w, r, http.StatusOK, response)
}
