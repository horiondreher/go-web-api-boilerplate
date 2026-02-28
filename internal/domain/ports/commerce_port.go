package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/pgsqlc"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
)

type CommercePort interface {
	UpsertInventoryForProduct(ctx context.Context, inventory NewInventory) (pgsqlc.Inventory, *domainerr.DomainError)
	CreateCartItem(ctx context.Context, item NewCartItem) (pgsqlc.CreateCartItemRow, *domainerr.DomainError)
	ListAreas(ctx context.Context, merchantID uuid.UUID, city string) ([]pgsqlc.ListAreasRow, *domainerr.DomainError)
	SetSessionArea(ctx context.Context, request SetSessionArea) (pgsqlc.GetSessionAreaByMerchantAndSessionRow, *domainerr.DomainError)
	CheckDeliveryAvailability(ctx context.Context, merchantID uuid.UUID, sessionID uuid.UUID) (bool, *domainerr.DomainError)
	ListDeliveryAreas(ctx context.Context, merchantID uuid.UUID) ([]pgsqlc.ListDeliveryAreasByMerchantRow, *domainerr.DomainError)
	CreateOrder(ctx context.Context, order NewOrder) (pgsqlc.CreateOrderRow, *domainerr.DomainError)
	UpdateOrderStatus(ctx context.Context, merchantID uuid.UUID, orderID uuid.UUID, status string) (pgsqlc.UpdateOrderStatusByMerchantRow, *domainerr.DomainError)
	CreatePaymentMethod(ctx context.Context, paymentMethod NewPaymentMethod) (pgsqlc.CreatePaymentMethodRow, *domainerr.DomainError)
	ListPaymentMethods(ctx context.Context, merchantID uuid.UUID) ([]pgsqlc.ListPaymentMethodsByMerchantRow, *domainerr.DomainError)
	PayOrder(ctx context.Context, payOrder PayOrder) (pgsqlc.MarkOrderPaidByMerchantRow, *domainerr.DomainError)
}
