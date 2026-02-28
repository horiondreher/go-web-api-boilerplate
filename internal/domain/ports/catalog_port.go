package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/pgsqlc"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
)

type CatalogPort interface {
	CreateCategory(ctx context.Context, category NewCategory) (CategorySummary, *domainerr.DomainError)
	ListCategories(ctx context.Context, merchantID uuid.UUID) ([]CategorySummary, *domainerr.DomainError)
	UpdateCategory(ctx context.Context, category UpdateCategory) (CategorySummary, *domainerr.DomainError)
	DeleteCategory(ctx context.Context, merchantID uuid.UUID, categoryID uuid.UUID) *domainerr.DomainError
	CreateProduct(ctx context.Context, product NewProduct) (pgsqlc.CreateProductRow, *domainerr.DomainError)
	ListProducts(ctx context.Context, merchantID uuid.UUID, category string) ([]ProductSummary, *domainerr.DomainError)
	GetProductByMerchantAndProductID(ctx context.Context, merchantID uuid.UUID, productID uuid.UUID) (pgsqlc.GetProductByMerchantAndIDRow, *domainerr.DomainError)
	CreateDiscount(ctx context.Context, discount NewDiscount) (pgsqlc.CreateDiscountRow, *domainerr.DomainError)
	CreateProductAddon(ctx context.Context, addon NewProductAddon) (pgsqlc.CreateProductAddonRow, *domainerr.DomainError)
}
