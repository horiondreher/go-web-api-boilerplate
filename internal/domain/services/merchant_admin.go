package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/pgsqlc"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/ports"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (service *ServiceManager) CreateMerchant(ctx context.Context, merchant ports.NewMerchant) (pgsqlc.CreateMerchantRow, *domainerr.DomainError) {
	createdMerchant, err := service.store.CreateMerchant(ctx, pgsqlc.CreateMerchantParams{
		Name:    merchant.Name,
		Slug:    merchant.Slug,
		Logo:    merchant.Logo,
		Number:  merchant.Number,
		Address: merchant.Address,
		Ntn:     merchant.NTN,
		Domain:  merchant.Domain,
		Type:    pgsqlc.MerchantType(merchant.Type),
	})
	if err != nil {
		return pgsqlc.CreateMerchantRow{}, domainerr.MatchPostgresError(err)
	}

	return createdMerchant, nil
}

func (service *ServiceManager) CreateBranch(ctx context.Context, branch ports.NewBranch) (pgsqlc.CreateBranchRow, *domainerr.DomainError) {
	deliveryRadiusKM := branch.DeliveryRadiusKM
	if deliveryRadiusKM == 0 {
		deliveryRadiusKM = 5
	}
	if deliveryRadiusKM <= 0 || deliveryRadiusKM > 50 {
		return pgsqlc.CreateBranchRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"delivery_radius_km": "must be greater than 0 and less than or equal to 50"}, errors.New("invalid delivery radius"))
	}

	createdBranch, err := service.store.CreateBranch(ctx, pgsqlc.CreateBranchParams{
		MerchantID:       branch.MerchantID,
		Name:             branch.Name,
		Code:             branch.Code,
		Address:          branch.Address,
		Latitude:         branch.Latitude,
		Longitude:        branch.Longitude,
		DeliveryRadiusKm: deliveryRadiusKM,
	})
	if err != nil {
		return pgsqlc.CreateBranchRow{}, domainerr.MatchPostgresError(err)
	}

	return createdBranch, nil
}

func (service *ServiceManager) CreateSubscription(ctx context.Context, subscription ports.NewSubscription) (pgsqlc.CreateSubscriptionRow, *domainerr.DomainError) {
	createdSubscription, err := service.store.CreateSubscription(ctx, pgsqlc.CreateSubscriptionParams{
		MerchantID: subscription.MerchantID,
		Plan:       subscription.Plan,
		Status:     pgsqlc.SubscriptionStatus(subscription.Status),
		StartsAt:   subscription.StartsAt,
		EndsAt:     subscription.EndsAt,
	})
	if err != nil {
		return pgsqlc.CreateSubscriptionRow{}, domainerr.MatchPostgresError(err)
	}

	return createdSubscription, nil
}

func (service *ServiceManager) CreateDeliveryArea(ctx context.Context, area ports.NewDeliveryArea) (pgsqlc.CreateDeliveryAreaRow, *domainerr.DomainError) {
	if strings.TrimSpace(area.Name) == "" {
		return pgsqlc.CreateDeliveryAreaRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"name": "must not be empty"}, errors.New("invalid area name"))
	}
	if strings.TrimSpace(area.City) == "" {
		return pgsqlc.CreateDeliveryAreaRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"city": "must not be empty"}, errors.New("invalid area city"))
	}
	if len(area.Polygon) < 3 {
		return pgsqlc.CreateDeliveryAreaRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"zones": "must include at least 3 points"}, errors.New("invalid zone points"))
	}

	polygon := make([]ports.DeliveryZonePoint, 0, len(area.Polygon))
	for _, point := range area.Polygon {
		if point.Lat < -90 || point.Lat > 90 || point.Lng < -180 || point.Lng > 180 {
			return pgsqlc.CreateDeliveryAreaRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"zones": "contains invalid coordinates"}, errors.New("invalid zone coordinates"))
		}
		polygon = append(polygon, ports.DeliveryZonePoint{Lat: point.Lat, Lng: point.Lng})
	}

	polygonPointsJSON, marshalErr := json.Marshal(polygon)
	if marshalErr != nil {
		return pgsqlc.CreateDeliveryAreaRow{}, domainerr.NewDomainError(http.StatusInternalServerError, domainerr.InternalError, "failed to encode polygon", marshalErr)
	}

	_, branchErr := service.store.GetBranchByMerchantAndID(ctx, pgsqlc.GetBranchByMerchantAndIDParams{MerchantID: area.MerchantID, ID: area.BranchID})
	if branchErr != nil {
		return pgsqlc.CreateDeliveryAreaRow{}, domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid merchant branch", branchErr)
	}

	createdArea, err := service.store.CreateDeliveryArea(ctx, pgsqlc.CreateDeliveryAreaParams{
		MerchantID:    area.MerchantID,
		BranchID:      area.BranchID,
		Name:          strings.TrimSpace(area.Name),
		City:          strings.TrimSpace(area.City),
		PolygonPoints: polygonPointsJSON,
	})
	if err != nil {
		return pgsqlc.CreateDeliveryAreaRow{}, domainerr.MatchPostgresError(err)
	}

	return createdArea, nil
}

func (service *ServiceManager) CreateVATRule(ctx context.Context, rule ports.NewVATRule) (pgsqlc.CreateVATRuleRow, *domainerr.DomainError) {
	paymentMethodType := pgsqlc.PaymentMethodType(rule.PaymentMethodType)
	if paymentMethodType != pgsqlc.PaymentMethodTypeCash && paymentMethodType != pgsqlc.PaymentMethodTypeCard {
		return pgsqlc.CreateVATRuleRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"payment_method_type": "must be cash or card"}, errors.New("invalid payment method type"))
	}

	if rule.VATPercent < 0 || rule.VATPercent > 100 {
		return pgsqlc.CreateVATRuleRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"vat_percent": "must be between 0 and 100"}, errors.New("invalid vat percent"))
	}

	vatPercentNumeric, vatErr := numericFromFloat64(rule.VATPercent)
	if vatErr != nil {
		return pgsqlc.CreateVATRuleRow{}, vatErr
	}

	productID := pgtype.UUID{}
	if rule.ProductID != nil {
		_, productErr := service.store.GetProductByMerchantAndID(ctx, pgsqlc.GetProductByMerchantAndIDParams{MerchantID: rule.MerchantID, ID: *rule.ProductID})
		if productErr != nil {
			return pgsqlc.CreateVATRuleRow{}, domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid merchant product", productErr)
		}
		productID = pgtype.UUID{Bytes: *rule.ProductID, Valid: true}
	}

	createdRule, err := service.store.CreateVATRule(ctx, pgsqlc.CreateVATRuleParams{
		MerchantID:        rule.MerchantID,
		ProductID:         productID,
		PaymentMethodType: paymentMethodType,
		VatPercent:        vatPercentNumeric,
	})
	if err != nil {
		return pgsqlc.CreateVATRuleRow{}, domainerr.MatchPostgresError(err)
	}

	return createdRule, nil
}

func (service *ServiceManager) ListDeliveryAreas(ctx context.Context, merchantID uuid.UUID) ([]pgsqlc.ListDeliveryAreasByMerchantRow, *domainerr.DomainError) {
	areas, err := service.store.ListDeliveryAreasByMerchant(ctx, merchantID)
	if err != nil {
		return nil, domainerr.MatchPostgresError(err)
	}

	for _, area := range areas {
		if len(area.PolygonPoints) == 0 {
			return nil, domainerr.NewDomainError(http.StatusInternalServerError, domainerr.InternalError, "invalid delivery area polygon", errors.New("polygon_points is empty"))
		}
	}

	return areas, nil
}

func (service *ServiceManager) ResolveMerchantContext(ctx context.Context, domain string) (ports.MerchantContext, *domainerr.DomainError) {
	merchantByDomain, err := service.store.GetMerchantByDomain(ctx, domain)
	if err != nil {
		return ports.MerchantContext{}, domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid merchant host", err)
	}

	subscription, err := service.store.GetLatestSubscriptionByMerchant(ctx, merchantByDomain.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ports.MerchantContext{
				MerchantID:         merchantByDomain.ID,
				MerchantSlug:       merchantByDomain.Slug,
				SubscriptionStatus: "trial",
			}, nil
		}
		return ports.MerchantContext{}, domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "subscription not found for merchant", err)
	}

	status := string(subscription.Status)
	if status != "trial" && status != "active" {
		return ports.MerchantContext{}, domainerr.NewDomainError(http.StatusPaymentRequired, "subscription/inactive", "Subscription is not active", errors.New("subscription inactive"))
	}

	return ports.MerchantContext{
		MerchantID:         merchantByDomain.ID,
		MerchantSlug:       merchantByDomain.Slug,
		MerchantType:       string(merchantByDomain.Type),
		SubscriptionStatus: status,
	}, nil
}
