package services

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/pgsqlc"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/ports"
	"github.com/stretchr/testify/require"
)

type fakeQuerierForCreateProduct struct {
	pgsqlc.Querier
	merchantType       pgsqlc.MerchantType
	createProductCalls int
}

func (fake *fakeQuerierForCreateProduct) GetMerchantByID(ctx context.Context, id uuid.UUID) (pgsqlc.GetMerchantByIDRow, error) {
	return pgsqlc.GetMerchantByIDRow{
		ID:   id,
		Type: fake.merchantType,
	}, nil
}

func (fake *fakeQuerierForCreateProduct) CreateProduct(ctx context.Context, arg pgsqlc.CreateProductParams) (pgsqlc.CreateProductRow, error) {
	fake.createProductCalls++
	return pgsqlc.CreateProductRow{
		ID:         uuid.New(),
		MerchantID: arg.MerchantID,
		Name:       arg.Name,
		Category:   "cakes",
		Sku:        arg.Sku,
		BasePrice:  arg.BasePrice,
	}, nil
}

func (fake *fakeQuerierForCreateProduct) EnsureProductCategory(ctx context.Context, arg pgsqlc.EnsureProductCategoryParams) (pgsqlc.EnsureProductCategoryRow, error) {
	return pgsqlc.EnsureProductCategoryRow{ID: uuid.New(), Name: arg.Name}, nil
}

func Test_ServiceManager_CreateProduct_MadeToOrderRule(t *testing.T) {
	t.Run("rejects made_to_order for non-bakery merchant", func(t *testing.T) {
		store := &fakeQuerierForCreateProduct{merchantType: pgsqlc.MerchantTypeRestaurant}
		service := NewServiceManager(store)

		_, err := service.CreateProduct(context.Background(), ports.NewProduct{
			MerchantID:  uuid.New(),
			Name:        "Chicken Karahi",
			Category:    "main_course",
			Sku:         "RST-KARAHI-001",
			BasePrice:   1599,
			MadeToOrder: true,
		})

		require.NotNil(t, err)
		require.Equal(t, http.StatusUnprocessableEntity, err.HTTPCode)
		require.Equal(t, 0, store.createProductCalls)
	})

	t.Run("allows made_to_order for bakery merchant", func(t *testing.T) {
		store := &fakeQuerierForCreateProduct{merchantType: pgsqlc.MerchantTypeBakery}
		service := NewServiceManager(store)

		product, err := service.CreateProduct(context.Background(), ports.NewProduct{
			MerchantID:  uuid.New(),
			Name:        "Chocolate Fudge Cake",
			Category:    "cakes",
			Sku:         "BK-CAKE-001",
			BasePrice:   1299,
			MadeToOrder: true,
		})

		require.Nil(t, err)
		require.Equal(t, "BK-CAKE-001", product.Sku)
		require.Equal(t, 1, store.createProductCalls)
	})
}
