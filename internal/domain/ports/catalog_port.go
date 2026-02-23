package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/pgsqlc"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
)

type CatalogPort interface {
	CreateProduct(ctx context.Context, product NewProduct) (pgsqlc.CreateProductRow, *domainerr.DomainError)
	GetProductByMerchantAndID(ctx context.Context, merchantID uuid.UUID, productID uuid.UUID) (pgsqlc.GetProductByMerchantAndIDRow, *domainerr.DomainError)
	CreateDiscount(ctx context.Context, discount NewDiscount) (pgsqlc.CreateDiscountRow, *domainerr.DomainError)
	CreateProductAddon(ctx context.Context, addon NewProductAddon) (pgsqlc.CreateProductAddonRow, *domainerr.DomainError)
}
