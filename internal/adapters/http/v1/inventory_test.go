package v1

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/horiondreher/go-web-api-boilerplate/internal/utils"
	"github.com/stretchr/testify/require"
)

func Test_Inventory_Upsert_MerchantProtection(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	bakerySlug := "bakery-" + utils.RandomString(6)
	bakeryDomain := bakerySlug + ".localhost"
	bakeryID := createMerchantForProductFlow(t, server, bakerySlug, bakeryDomain, "bakery")
	createSubscriptionForProductFlow(t, server, bakeryID, bakeryDomain, "active")
	bakeryAccessToken := createAccessTokenForMerchantTest(t, server, bakeryDomain)

	restaurantSlug := "restaurant-" + utils.RandomString(6)
	restaurantDomain := restaurantSlug + ".localhost"
	restaurantID := createMerchantForProductFlow(t, server, restaurantSlug, restaurantDomain, "restaurant")
	createSubscriptionForProductFlow(t, server, restaurantID, restaurantDomain, "active")
	restaurantAccessToken := createAccessTokenForMerchantTest(t, server, restaurantDomain)

	bakeryProductID := createProductForProductFlow(t, server, bakeryDomain, bakeryAccessToken, `{"name":"Cake","sku":"BK-INV-001","base_price":999}`, http.StatusCreated)
	restaurantProductID := createProductForProductFlow(t, server, restaurantDomain, restaurantAccessToken, `{"name":"Biryani","sku":"RST-INV-001","base_price":899}`, http.StatusCreated)

	updateReq, err := http.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/owner/inventory/%s", bakeryProductID), bytes.NewBufferString(`{"in_stock":40}`))
	require.NoError(t, err)
	updateReq.Host = bakeryDomain
	setBearerToken(updateReq, bakeryAccessToken)
	updateRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(updateRecorder, updateReq)
	require.Equal(t, http.StatusOK, updateRecorder.Code)

	crossMerchantReq, err := http.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/owner/inventory/%s", restaurantProductID), bytes.NewBufferString(`{"in_stock":10}`))
	require.NoError(t, err)
	crossMerchantReq.Host = bakeryDomain
	setBearerToken(crossMerchantReq, bakeryAccessToken)
	crossMerchantRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(crossMerchantRecorder, crossMerchantReq)
	require.Equal(t, http.StatusUnauthorized, crossMerchantRecorder.Code)
}
