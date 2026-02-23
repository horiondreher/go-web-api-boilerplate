package services

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/pgsqlc"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/ports"
)

func (service *ServiceManager) CreateProduct(ctx context.Context, product ports.NewProduct) (pgsqlc.CreateProductRow, *domainerr.DomainError) {
	merchant, merchantErr := service.store.GetMerchantByID(ctx, product.MerchantID)
	if merchantErr != nil {
		return pgsqlc.CreateProductRow{}, domainerr.MatchPostgresError(merchantErr)
	}

	if product.MadeToOrder && merchant.Type != pgsqlc.MerchantTypeBakery {
		return pgsqlc.CreateProductRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"made_to_order": "only allowed for bakery"}, errors.New("made_to_order only allowed for bakery"))
	}

	createdProduct, err := service.store.CreateProduct(ctx, pgsqlc.CreateProductParams{
		MerchantID:           product.MerchantID,
		Name:                 product.Name,
		Sku:                  product.Sku,
		BasePrice:            product.BasePrice,
		IsPreorder:           product.IsPreorder,
		MadeToOrder:          product.MadeToOrder,
		RequiresPrescription: product.RequiresPrescription,
		AvailableForDelivery: product.AvailableForDelivery,
		AvailableForPickup:   product.AvailableForPickup,
	})
	if err != nil {
		return pgsqlc.CreateProductRow{}, domainerr.MatchPostgresError(err)
	}

	return createdProduct, nil
}

func (service *ServiceManager) GetProductByMerchantAndID(ctx context.Context, merchantID uuid.UUID, productID uuid.UUID) (pgsqlc.GetProductByMerchantAndIDRow, *domainerr.DomainError) {
	product, err := service.store.GetProductByMerchantAndID(ctx, pgsqlc.GetProductByMerchantAndIDParams{
		MerchantID: merchantID,
		ID:         productID,
	})
	if err != nil {
		return pgsqlc.GetProductByMerchantAndIDRow{}, domainerr.MatchPostgresError(err)
	}

	return product, nil
}

func (service *ServiceManager) CreateDiscount(ctx context.Context, discount ports.NewDiscount) (pgsqlc.CreateDiscountRow, *domainerr.DomainError) {
	discountValue, valueErr := numericFromFloat64(discount.Value)
	if valueErr != nil {
		return pgsqlc.CreateDiscountRow{}, valueErr
	}

	createdDiscount, err := service.store.CreateDiscount(ctx, pgsqlc.CreateDiscountParams{
		MerchantID: discount.MerchantID,
		ProductID:  discount.ProductID,
		Code:       discount.Code,
		Name:       discount.Name,
		Type:       pgsqlc.DiscountType(discount.Type),
		Value:      discountValue,
		StartsAt:   discount.StartsAt,
		EndsAt:     discount.EndsAt,
	})
	if err != nil {
		return pgsqlc.CreateDiscountRow{}, domainerr.MatchPostgresError(err)
	}

	return createdDiscount, nil
}

func (service *ServiceManager) CreateProductAddon(ctx context.Context, addon ports.NewProductAddon) (pgsqlc.CreateProductAddonRow, *domainerr.DomainError) {
	createdAddon, err := service.store.CreateProductAddon(ctx, pgsqlc.CreateProductAddonParams{
		MerchantID: addon.MerchantID,
		ProductID:  addon.ProductID,
		Name:       addon.Name,
		Price:      addon.Price,
	})
	if err != nil {
		return pgsqlc.CreateProductAddonRow{}, domainerr.MatchPostgresError(err)
	}

	return createdAddon, nil
}
