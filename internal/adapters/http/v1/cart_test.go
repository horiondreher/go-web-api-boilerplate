package v1

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/utils"
	"github.com/stretchr/testify/require"
)

func Test_Cart_CreateItem_MerchantAwareFlow(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	bakerySlug := "bakery-" + utils.RandomString(6)
	bakeryDomain := bakerySlug + ".localhost"
	bakeryID := createMerchantForProductFlow(t, server, bakerySlug, bakeryDomain, "bakery")
	createSubscriptionForProductFlow(t, server, bakeryID, bakeryDomain, "active")
	bakeryAccessToken := createAccessTokenForMerchantTest(t, server, bakeryDomain)

	productBody := `{"name":"Chocolate Fudge Cake","sku":"BK-CART-001","base_price":1299}`
	productID := createProductForProductFlow(t, server, bakeryDomain, bakeryAccessToken, productBody, http.StatusCreated)

	inventoryReq, err := http.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/owner/inventory/%s", productID), bytes.NewBufferString(`{"in_stock":5}`))
	require.NoError(t, err)
	inventoryReq.Host = bakeryDomain
	setBearerToken(inventoryReq, bakeryAccessToken)
	inventoryRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(inventoryRecorder, inventoryReq)
	require.Equal(t, http.StatusOK, inventoryRecorder.Code)

	sessionID := createFrontendSessionIDForCartTest()

	addReq, err := http.NewRequest(http.MethodPost, "/api/v1/owner/cart/items", bytes.NewBufferString(fmt.Sprintf(`{"session_id":"%s","product_id":"%s","quantity":2,"vat_percent":15,"note":"Happy birthday"}`, sessionID, productID)))
	require.NoError(t, err)
	addReq.Host = bakeryDomain
	setBearerToken(addReq, bakeryAccessToken)
	addRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(addRecorder, addReq)
	require.Equal(t, http.StatusOK, addRecorder.Code)

	insufficientReq, err := http.NewRequest(http.MethodPost, "/api/v1/owner/cart/items", bytes.NewBufferString(fmt.Sprintf(`{"session_id":"%s","product_id":"%s","quantity":10,"vat_percent":15}`, sessionID, productID)))
	require.NoError(t, err)
	insufficientReq.Host = bakeryDomain
	setBearerToken(insufficientReq, bakeryAccessToken)
	insufficientRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(insufficientRecorder, insufficientReq)
	require.Equal(t, http.StatusConflict, insufficientRecorder.Code)
}

func Test_Cart_CreateItem_GuestWithoutJWT(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	bakerySlug := "bakery-" + utils.RandomString(6)
	bakeryDomain := bakerySlug + ".localhost"
	bakeryID := createMerchantForProductFlow(t, server, bakerySlug, bakeryDomain, "bakery")
	createSubscriptionForProductFlow(t, server, bakeryID, bakeryDomain, "active")
	bakeryAccessToken := createAccessTokenForMerchantTest(t, server, bakeryDomain)

	productBody := `{"name":"Guest Cart Cake","sku":"BK-CART-GUEST-001","base_price":1399}`
	productID := createProductForProductFlow(t, server, bakeryDomain, bakeryAccessToken, productBody, http.StatusCreated)

	inventoryReq, err := http.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/owner/inventory/%s", productID), bytes.NewBufferString(`{"in_stock":5}`))
	require.NoError(t, err)
	inventoryReq.Host = bakeryDomain
	setBearerToken(inventoryReq, bakeryAccessToken)
	inventoryRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(inventoryRecorder, inventoryReq)
	require.Equal(t, http.StatusOK, inventoryRecorder.Code)

	sessionID := createFrontendSessionIDForCartTest()

	addReq, err := http.NewRequest(http.MethodPost, "/api/v1/owner/cart/items", bytes.NewBufferString(fmt.Sprintf(`{"session_id":"%s","product_id":"%s","quantity":1,"vat_percent":15}`, sessionID, productID)))
	require.NoError(t, err)
	addReq.Host = bakeryDomain
	addRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(addRecorder, addReq)
	require.Equal(t, http.StatusOK, addRecorder.Code)
}

func createFrontendSessionIDForCartTest() uuid.UUID {
	return uuid.New()
}
