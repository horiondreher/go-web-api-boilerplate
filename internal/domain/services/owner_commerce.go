package services

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/pgsqlc"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/ports"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (service *ServiceManager) UpsertInventoryForProduct(ctx context.Context, inventory ports.NewInventory) (pgsqlc.Inventory, *domainerr.DomainError) {
	_, productErr := service.GetProductByMerchantAndProductID(ctx, inventory.MerchantID, inventory.ProductID)
	if productErr != nil {
		return pgsqlc.Inventory{}, domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid merchant product", productErr)
	}

	updatedInventory, err := service.store.UpsertInventoryForProduct(ctx, pgsqlc.UpsertInventoryForProductParams{
		MerchantID: inventory.MerchantID,
		ProductID:  inventory.ProductID,
		InStock:    inventory.InStock,
	})
	if err != nil {
		return pgsqlc.Inventory{}, domainerr.MatchPostgresError(err)
	}

	return updatedInventory, nil
}

func (service *ServiceManager) CreateCartItem(ctx context.Context, item ports.NewCartItem) (pgsqlc.CreateCartItemRow, *domainerr.DomainError) {
	if item.VATPercent < 0 || item.VATPercent > 100 {
		return pgsqlc.CreateCartItemRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"vat_percent": "must be between 0 and 100"}, errors.New("invalid vat percent"))
	}

	product, productErr := service.GetProductByMerchantAndProductID(ctx, item.MerchantID, item.ProductID)
	if productErr != nil {
		return pgsqlc.CreateCartItemRow{}, domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid merchant product", productErr)
	}

	vatPercent, vatErr := numericFromFloat64(item.VATPercent)
	if vatErr != nil {
		return pgsqlc.CreateCartItemRow{}, vatErr
	}

	_, reserveErr := service.store.ReserveInventory(ctx, pgsqlc.ReserveInventoryParams{
		MerchantID: item.MerchantID,
		ProductID:  item.ProductID,
		Reserved:   item.Quantity,
	})
	if reserveErr != nil {
		if errors.Is(reserveErr, pgx.ErrNoRows) {
			return pgsqlc.CreateCartItemRow{}, domainerr.NewDomainError(http.StatusConflict, domainerr.QueryError, "insufficient stock", reserveErr)
		}
		return pgsqlc.CreateCartItemRow{}, domainerr.MatchPostgresError(reserveErr)
	}

	cart, cartErr := service.getOrCreateActiveCart(ctx, item.MerchantID, item.SessionID)
	if cartErr != nil {
		return pgsqlc.CreateCartItemRow{}, cartErr
	}

	note := pgtype.Text{String: item.Note, Valid: item.HasNote}
	prescription := pgtype.Text{String: item.PrescriptionRef, Valid: item.HasPrescription}

	createdItem, err := service.store.CreateCartItem(ctx, pgsqlc.CreateCartItemParams{
		MerchantID:      item.MerchantID,
		CartID:          cart.ID,
		ProductID:       item.ProductID,
		Quantity:        item.Quantity,
		UnitPrice:       product.BasePrice,
		VatPercent:      vatPercent,
		Note:            note,
		PrescriptionRef: prescription,
	})
	if err != nil {
		return pgsqlc.CreateCartItemRow{}, domainerr.MatchPostgresError(err)
	}

	return createdItem, nil
}

func (service *ServiceManager) getOrCreateActiveCart(ctx context.Context, merchantID uuid.UUID, sessionID uuid.UUID) (pgsqlc.Cart, *domainerr.DomainError) {
	cart, err := service.store.GetActiveCartByMerchantAndSession(ctx, pgsqlc.GetActiveCartByMerchantAndSessionParams{
		MerchantID: merchantID,
		SessionID:  sessionID,
	})
	if err == nil {
		return cart, nil
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return pgsqlc.Cart{}, domainerr.MatchPostgresError(err)
	}

	createdCart, createErr := service.store.CreateCart(ctx, pgsqlc.CreateCartParams{
		MerchantID: merchantID,
		SessionID:  sessionID,
	})
	if createErr != nil {
		return pgsqlc.Cart{}, domainerr.MatchPostgresError(createErr)
	}

	return createdCart, nil
}
