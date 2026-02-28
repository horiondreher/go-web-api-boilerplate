package services

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/pgsqlc"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/ports"
	"github.com/jackc/pgx/v5"
)

func (service *ServiceManager) CreateCategory(ctx context.Context, category ports.NewCategory) (ports.CategorySummary, *domainerr.DomainError) {
	name := strings.ToLower(strings.TrimSpace(category.Name))
	if name == "" {
		return ports.CategorySummary{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"name": "must not be empty"}, errors.New("invalid category name"))
	}

	createdCategory, err := service.store.CreateCategory(ctx, pgsqlc.CreateCategoryParams{
		MerchantID: category.MerchantID,
		Name:       name,
	})
	if err != nil {
		return ports.CategorySummary{}, domainerr.MatchPostgresError(err)
	}

	return ports.CategorySummary{ID: createdCategory.ID, MerchantID: createdCategory.MerchantID, Name: createdCategory.Name}, nil
}

func (service *ServiceManager) ListCategories(ctx context.Context, merchantID uuid.UUID) ([]ports.CategorySummary, *domainerr.DomainError) {
	rows, err := service.store.ListCategoriesByMerchant(ctx, merchantID)
	if err != nil {
		return nil, domainerr.MatchPostgresError(err)
	}

	categories := make([]ports.CategorySummary, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, ports.CategorySummary{ID: row.ID, MerchantID: row.MerchantID, Name: row.Name})
	}

	return categories, nil
}

func (service *ServiceManager) UpdateCategory(ctx context.Context, category ports.UpdateCategory) (ports.CategorySummary, *domainerr.DomainError) {
	name := strings.ToLower(strings.TrimSpace(category.Name))
	if name == "" {
		return ports.CategorySummary{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"name": "must not be empty"}, errors.New("invalid category name"))
	}

	updatedCategory, err := service.store.UpdateCategoryByMerchantAndID(ctx, pgsqlc.UpdateCategoryByMerchantAndIDParams{
		MerchantID: category.MerchantID,
		ID:         category.CategoryID,
		Name:       name,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ports.CategorySummary{}, domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid merchant category", err)
		}
		return ports.CategorySummary{}, domainerr.MatchPostgresError(err)
	}

	return ports.CategorySummary{ID: updatedCategory.ID, MerchantID: updatedCategory.MerchantID, Name: updatedCategory.Name}, nil
}

func (service *ServiceManager) DeleteCategory(ctx context.Context, merchantID uuid.UUID, categoryID uuid.UUID) *domainerr.DomainError {
	count, countErr := service.store.CountActiveProductsByMerchantAndCategory(ctx, pgsqlc.CountActiveProductsByMerchantAndCategoryParams{
		MerchantID: merchantID,
		CategoryID: categoryID,
	})
	if countErr != nil {
		return domainerr.MatchPostgresError(countErr)
	}
	if count > 0 {
		return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"category_id": "cannot delete category linked to products"}, errors.New("category linked to products"))
	}

	if err := service.store.DeleteCategoryByMerchantAndID(ctx, pgsqlc.DeleteCategoryByMerchantAndIDParams{MerchantID: merchantID, ID: categoryID}); err != nil {
		return domainerr.MatchPostgresError(err)
	}

	return nil
}

func (service *ServiceManager) CreateProduct(ctx context.Context, product ports.NewProduct) (pgsqlc.CreateProductRow, *domainerr.DomainError) {
	merchant, merchantErr := service.store.GetMerchantByID(ctx, product.MerchantID)
	if merchantErr != nil {
		return pgsqlc.CreateProductRow{}, domainerr.MatchPostgresError(merchantErr)
	}

	category := strings.TrimSpace(product.Category)
	if category == "" {
		return pgsqlc.CreateProductRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"category": "must not be empty"}, errors.New("invalid product category"))
	}
	category = strings.ToLower(category)

	if product.MadeToOrder && merchant.Type != pgsqlc.MerchantTypeBakery {
		return pgsqlc.CreateProductRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"made_to_order": "only allowed for bakery"}, errors.New("made_to_order only allowed for bakery"))
	}

	ensuredCategory, ensuredCategoryErr := service.store.EnsureProductCategory(ctx, pgsqlc.EnsureProductCategoryParams{
		MerchantID: product.MerchantID,
		Name:       category,
	})
	if ensuredCategoryErr != nil {
		return pgsqlc.CreateProductRow{}, domainerr.MatchPostgresError(ensuredCategoryErr)
	}

	createdProduct, err := service.store.CreateProduct(ctx, pgsqlc.CreateProductParams{
		MerchantID:           product.MerchantID,
		Name:                 product.Name,
		CategoryID:           ensuredCategory.ID,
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

func (service *ServiceManager) ListProducts(ctx context.Context, merchantID uuid.UUID, category string) ([]ports.ProductSummary, *domainerr.DomainError) {
	requestedCategory := strings.TrimSpace(category)

	products := make([]ports.ProductSummary, 0)
	if requestedCategory == "" {
		rows, err := service.store.ListProductsByMerchant(ctx, merchantID)
		if err != nil {
			return nil, domainerr.MatchPostgresError(err)
		}

		products = make([]ports.ProductSummary, 0, len(rows))
		for _, row := range rows {
			products = append(products, ports.ProductSummary{
				ID:                   row.ID,
				MerchantID:           row.MerchantID,
				Name:                 row.Name,
				Category:             row.Category,
				Sku:                  row.Sku,
				BasePrice:            row.BasePrice,
				IsPreorder:           row.IsPreorder,
				MadeToOrder:          row.MadeToOrder,
				RequiresPrescription: row.RequiresPrescription,
				AvailableForDelivery: row.AvailableForDelivery,
				AvailableForPickup:   row.AvailableForPickup,
			})
		}

		return products, nil
	}

	rows, err := service.store.ListProductsByMerchantAndCategory(ctx, pgsqlc.ListProductsByMerchantAndCategoryParams{
		MerchantID: merchantID,
		Category:   requestedCategory,
	})
	if err != nil {
		return nil, domainerr.MatchPostgresError(err)
	}

	products = make([]ports.ProductSummary, 0, len(rows))
	for _, row := range rows {
		products = append(products, ports.ProductSummary{
			ID:                   row.ID,
			MerchantID:           row.MerchantID,
			Name:                 row.Name,
			Category:             row.Category,
			Sku:                  row.Sku,
			BasePrice:            row.BasePrice,
			IsPreorder:           row.IsPreorder,
			MadeToOrder:          row.MadeToOrder,
			RequiresPrescription: row.RequiresPrescription,
			AvailableForDelivery: row.AvailableForDelivery,
			AvailableForPickup:   row.AvailableForPickup,
		})
	}

	return products, nil
}

func (service *ServiceManager) GetProductByMerchantAndProductID(ctx context.Context, merchantID uuid.UUID, productID uuid.UUID) (pgsqlc.GetProductByMerchantAndIDRow, *domainerr.DomainError) {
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
