package v1

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/http/httperr"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/http/httputils"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/ports"
)

type CreateMerchantRequestDto struct {
	Name    string `json:"name" validate:"required"`
	Slug    string `json:"slug" validate:"required"`
	Logo    string `json:"logo"`
	Number  string `json:"number"`
	Address string `json:"address"`
	NTN     string `json:"ntn"`
	Domain  string `json:"domain" validate:"required"`
	Type    string `json:"type" validate:"required,oneof=bakery pharmacy restaurant"`
}

type CreateMerchantResponseDto struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Logo      string    `json:"logo"`
	Number    string    `json:"number"`
	Address   string    `json:"address"`
	NTN       string    `json:"ntn"`
	Domain    string    `json:"domain"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

func (adapter *HTTPAdapter) createMerchant(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	reqDto, err := httputils.Decode[CreateMerchantRequestDto](r)
	if err != nil {
		return err
	}

	validationErr := validate.Struct(reqDto)
	if validationErr != nil {
		return httperr.MatchValidationError(validationErr)
	}

	merchant, serviceErr := adapter.userService.CreateMerchant(r.Context(), ports.NewMerchant{
		Name:    reqDto.Name,
		Slug:    reqDto.Slug,
		Logo:    reqDto.Logo,
		Number:  reqDto.Number,
		Address: reqDto.Address,
		NTN:     reqDto.NTN,
		Domain:  reqDto.Domain,
		Type:    reqDto.Type,
	})
	if serviceErr != nil {
		return serviceErr
	}

	return httputils.Encode(w, r, http.StatusCreated, CreateMerchantResponseDto{
		ID:        merchant.ID,
		Name:      merchant.Name,
		Slug:      merchant.Slug,
		Logo:      merchant.Logo,
		Number:    merchant.Number,
		Address:   merchant.Address,
		NTN:       merchant.Ntn,
		Domain:    merchant.Domain,
		Type:      string(merchant.Type),
		CreatedAt: merchant.CreatedAt,
	})
}

type CreateBranchRequestDto struct {
	MerchantID       string   `json:"merchant_id" validate:"required,uuid"`
	Name             string   `json:"name" validate:"required"`
	Code             string   `json:"code" validate:"required"`
	Address          string   `json:"address" validate:"required"`
	Latitude         *float64 `json:"latitude" validate:"required,gte=-90,lte=90"`
	Longitude        *float64 `json:"longitude" validate:"required,gte=-180,lte=180"`
	DeliveryRadiusKM *float64 `json:"delivery_radius_km" validate:"omitempty,gt=0,lte=50"`
}

type CreateBranchResponseDto struct {
	ID               uuid.UUID `json:"id"`
	MerchantID       uuid.UUID `json:"merchant_id"`
	Name             string    `json:"name"`
	Code             string    `json:"code"`
	Address          string    `json:"address"`
	Latitude         float64   `json:"latitude"`
	Longitude        float64   `json:"longitude"`
	DeliveryRadiusKM float64   `json:"delivery_radius_km"`
}

func (adapter *HTTPAdapter) createBranch(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	reqDto, err := httputils.Decode[CreateBranchRequestDto](r)
	if err != nil {
		return err
	}

	validationErr := validate.Struct(reqDto)
	if validationErr != nil {
		return httperr.MatchValidationError(validationErr)
	}

	merchantID, parseErr := uuid.Parse(reqDto.MerchantID)
	if parseErr != nil {
		return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"merchant_id": "The field must be a valid uuid"}, parseErr)
	}

	branch, serviceErr := adapter.userService.CreateBranch(r.Context(), ports.NewBranch{
		MerchantID: merchantID,
		Name:       reqDto.Name,
		Code:       reqDto.Code,
		Address:    reqDto.Address,
		Latitude:   *reqDto.Latitude,
		Longitude:  *reqDto.Longitude,
		DeliveryRadiusKM: func() float64 {
			if reqDto.DeliveryRadiusKM == nil {
				return 0
			}
			return *reqDto.DeliveryRadiusKM
		}(),
	})
	if serviceErr != nil {
		return serviceErr
	}

	return httputils.Encode(w, r, http.StatusCreated, CreateBranchResponseDto{
		ID:               branch.ID,
		MerchantID:       branch.MerchantID,
		Name:             branch.Name,
		Code:             branch.Code,
		Address:          branch.Address,
		Latitude:         branch.Latitude,
		Longitude:        branch.Longitude,
		DeliveryRadiusKM: branch.DeliveryRadiusKm,
	})
}

type CreateSubscriptionRequestDto struct {
	MerchantID string    `json:"merchant_id" validate:"required,uuid"`
	Plan       string    `json:"plan" validate:"required"`
	Status     string    `json:"status" validate:"required,oneof=trial active past_due suspended canceled"`
	StartsAt   time.Time `json:"starts_at"`
	EndsAt     time.Time `json:"ends_at"`
}

type CreateSubscriptionResponseDto struct {
	ID         uuid.UUID `json:"id"`
	MerchantID uuid.UUID `json:"merchant_id"`
	Plan       string    `json:"plan"`
	Status     string    `json:"status"`
	StartsAt   time.Time `json:"starts_at"`
	EndsAt     time.Time `json:"ends_at"`
}

type CreateDeliveryAreaRequestDto struct {
	Name  string                 `json:"name" validate:"required"`
	City  string                 `json:"city" validate:"required"`
	Zones []DeliveryZonePointDto `json:"zones" validate:"required,min=3,dive"`
}

type CreateDeliveryAreaResponseDto struct {
	ID         uuid.UUID              `json:"id"`
	MerchantID uuid.UUID              `json:"merchant_id"`
	BranchID   uuid.UUID              `json:"branch_id"`
	Name       string                 `json:"name"`
	City       string                 `json:"city"`
	Zones      []DeliveryZonePointDto `json:"zones"`
	CreatedAt  time.Time              `json:"created_at"`
}

type DeliveryZonePointDto struct {
	Lat float64 `json:"lat" validate:"gte=-90,lte=90"`
	Lng float64 `json:"lng" validate:"gte=-180,lte=180"`
}

type CreateVATRuleRequestDto struct {
	ProductID         *string `json:"product_id" validate:"omitempty,uuid"`
	PaymentMethodType string  `json:"payment_method_type" validate:"required,oneof=cash card"`
	VATPercent        float64 `json:"vat_percent" validate:"required,gte=0,lte=100"`
}

type CreateVATRuleResponseDto struct {
	ID                uuid.UUID  `json:"id"`
	MerchantID        uuid.UUID  `json:"merchant_id"`
	ProductID         *uuid.UUID `json:"product_id"`
	PaymentMethodType string     `json:"payment_method_type"`
	VATPercent        float64    `json:"vat_percent"`
	CreatedAt         time.Time  `json:"created_at"`
}

func (adapter *HTTPAdapter) createDeliveryArea(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	merchantCtx, merchantErr := adapter.resolveMerchantFromRequest(r)
	if merchantErr != nil {
		return merchantErr
	}

	branchID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"id": "The field must be a valid uuid"}, parseErr)
	}

	reqDto, err := httputils.Decode[CreateDeliveryAreaRequestDto](r)
	if err != nil {
		return err
	}

	validationErr := validate.Struct(reqDto)
	if validationErr != nil {
		return httperr.MatchValidationError(validationErr)
	}

	area, serviceErr := adapter.userService.CreateDeliveryArea(r.Context(), ports.NewDeliveryArea{
		MerchantID: merchantCtx.MerchantID,
		BranchID:   branchID,
		Name:       reqDto.Name,
		City:       reqDto.City,
		Polygon:    mapDeliveryZonePointsToPort(reqDto.Zones),
	})
	if serviceErr != nil {
		return serviceErr
	}

	zones, zonesErr := decodeDeliveryZonePoints(area.PolygonPoints)
	if zonesErr != nil {
		return domainerr.NewDomainError(http.StatusInternalServerError, domainerr.InternalError, "invalid delivery area zones", zonesErr)
	}

	return httputils.Encode(w, r, http.StatusCreated, CreateDeliveryAreaResponseDto{
		ID:         area.ID,
		MerchantID: area.MerchantID,
		BranchID:   area.BranchID,
		Name:       area.Name,
		City:       area.City,
		Zones:      zones,
		CreatedAt:  area.CreatedAt,
	})
}

func mapDeliveryZonePointsToPort(polygon []DeliveryZonePointDto) []ports.DeliveryZonePoint {
	points := make([]ports.DeliveryZonePoint, 0, len(polygon))
	for _, point := range polygon {
		points = append(points, ports.DeliveryZonePoint{Lat: point.Lat, Lng: point.Lng})
	}
	return points
}

func decodeDeliveryZonePoints(raw []byte) ([]DeliveryZonePointDto, error) {
	polygon := make([]DeliveryZonePointDto, 0)
	if err := json.Unmarshal(raw, &polygon); err != nil {
		return nil, err
	}
	return polygon, nil
}

func (adapter *HTTPAdapter) createVATRule(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	merchantCtx, merchantErr := adapter.resolveMerchantFromRequest(r)
	if merchantErr != nil {
		return merchantErr
	}

	reqDto, err := httputils.Decode[CreateVATRuleRequestDto](r)
	if err != nil {
		return err
	}

	validationErr := validate.Struct(reqDto)
	if validationErr != nil {
		return httperr.MatchValidationError(validationErr)
	}

	var productID *uuid.UUID
	if reqDto.ProductID != nil {
		parsedProductID, parseErr := uuid.Parse(*reqDto.ProductID)
		if parseErr != nil {
			return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"product_id": "The field must be a valid uuid"}, parseErr)
		}
		productID = &parsedProductID
	}

	rule, serviceErr := adapter.userService.CreateVATRule(r.Context(), ports.NewVATRule{
		MerchantID:        merchantCtx.MerchantID,
		ProductID:         productID,
		PaymentMethodType: reqDto.PaymentMethodType,
		VATPercent:        reqDto.VATPercent,
	})
	if serviceErr != nil {
		return serviceErr
	}

	var responseProductID *uuid.UUID
	if rule.ProductID.Valid {
		id := uuid.UUID(rule.ProductID.Bytes)
		responseProductID = &id
	}

	vatPercentValue, vatPercentErr := rule.VatPercent.Float64Value()
	if vatPercentErr != nil || !vatPercentValue.Valid {
		return domainerr.NewDomainError(http.StatusInternalServerError, domainerr.InternalError, "invalid numeric value", errors.New("invalid vat_percent numeric"))
	}

	return httputils.Encode(w, r, http.StatusCreated, CreateVATRuleResponseDto{
		ID:                rule.ID,
		MerchantID:        rule.MerchantID,
		ProductID:         responseProductID,
		PaymentMethodType: string(rule.PaymentMethodType),
		VATPercent:        vatPercentValue.Float64,
		CreatedAt:         rule.CreatedAt,
	})
}

func (adapter *HTTPAdapter) createSubscription(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	reqDto, err := httputils.Decode[CreateSubscriptionRequestDto](r)
	if err != nil {
		return err
	}

	validationErr := validate.Struct(reqDto)
	if validationErr != nil {
		return httperr.MatchValidationError(validationErr)
	}

	merchantID, parseErr := uuid.Parse(reqDto.MerchantID)
	if parseErr != nil {
		return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"merchant_id": "The field must be a valid uuid"}, parseErr)
	}

	startsAt := reqDto.StartsAt
	endsAt := reqDto.EndsAt

	if startsAt.IsZero() {
		startsAt = time.Now().UTC()
	}
	if endsAt.IsZero() {
		endsAt = startsAt.Add(30 * 24 * time.Hour)
	}
	if !startsAt.Before(endsAt) {
		return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"ends_at": "must be after starts_at"}, errors.New("invalid subscription dates"))
	}

	subscription, serviceErr := adapter.userService.CreateSubscription(r.Context(), ports.NewSubscription{
		MerchantID: merchantID,
		Plan:       reqDto.Plan,
		Status:     reqDto.Status,
		StartsAt:   startsAt,
		EndsAt:     endsAt,
	})
	if serviceErr != nil {
		return serviceErr
	}

	return httputils.Encode(w, r, http.StatusCreated, CreateSubscriptionResponseDto{
		ID:         subscription.ID,
		MerchantID: subscription.MerchantID,
		Plan:       subscription.Plan,
		Status:     string(subscription.Status),
		StartsAt:   subscription.StartsAt,
		EndsAt:     subscription.EndsAt,
	})
}
