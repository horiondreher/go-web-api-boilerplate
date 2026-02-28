package v1

import (
	"bytes"
	"encoding/json"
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

func Test_Cart_CreateItem_SameSession_ReusesSameCart(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	bakerySlug := "bakery-" + utils.RandomString(6)
	bakeryDomain := bakerySlug + ".localhost"
	bakeryID := createMerchantForProductFlow(t, server, bakerySlug, bakeryDomain, "bakery")
	createSubscriptionForProductFlow(t, server, bakeryID, bakeryDomain, "active")
	bakeryAccessToken := createAccessTokenForMerchantTest(t, server, bakeryDomain)

	productBody1 := `{"name":"Session Cart Cake","sku":"BK-CART-SAME-001","base_price":1299}`
	productID1 := createProductForProductFlow(t, server, bakeryDomain, bakeryAccessToken, productBody1, http.StatusCreated)

	productBody2 := `{"name":"Session Cart Brownie","sku":"BK-CART-SAME-002","base_price":899}`
	productID2 := createProductForProductFlow(t, server, bakeryDomain, bakeryAccessToken, productBody2, http.StatusCreated)

	inventoryReq1, err := http.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/owner/inventory/%s", productID1), bytes.NewBufferString(`{"in_stock":5}`))
	require.NoError(t, err)
	inventoryReq1.Host = bakeryDomain
	setBearerToken(inventoryReq1, bakeryAccessToken)
	inventoryRecorder1 := httptest.NewRecorder()
	server.router.ServeHTTP(inventoryRecorder1, inventoryReq1)
	require.Equal(t, http.StatusOK, inventoryRecorder1.Code)

	inventoryReq2, err := http.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/owner/inventory/%s", productID2), bytes.NewBufferString(`{"in_stock":5}`))
	require.NoError(t, err)
	inventoryReq2.Host = bakeryDomain
	setBearerToken(inventoryReq2, bakeryAccessToken)
	inventoryRecorder2 := httptest.NewRecorder()
	server.router.ServeHTTP(inventoryRecorder2, inventoryReq2)
	require.Equal(t, http.StatusOK, inventoryRecorder2.Code)

	sessionID := createFrontendSessionIDForCartTest()

	firstAddReq, err := http.NewRequest(http.MethodPost, "/api/v1/owner/cart/items", bytes.NewBufferString(fmt.Sprintf(`{"session_id":"%s","product_id":"%s","quantity":1,"vat_percent":15}`, sessionID, productID1)))
	require.NoError(t, err)
	firstAddReq.Host = bakeryDomain
	setBearerToken(firstAddReq, bakeryAccessToken)
	firstAddRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(firstAddRecorder, firstAddReq)
	require.Equal(t, http.StatusOK, firstAddRecorder.Code)

	secondAddReq, err := http.NewRequest(http.MethodPost, "/api/v1/owner/cart/items", bytes.NewBufferString(fmt.Sprintf(`{"session_id":"%s","product_id":"%s","quantity":1,"vat_percent":15}`, sessionID, productID2)))
	require.NoError(t, err)
	secondAddReq.Host = bakeryDomain
	setBearerToken(secondAddReq, bakeryAccessToken)
	secondAddRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(secondAddRecorder, secondAddReq)
	require.Equal(t, http.StatusOK, secondAddRecorder.Code)

	var firstResp createCartItemResponseForOrderTest
	err = json.Unmarshal(firstAddRecorder.Body.Bytes(), &firstResp)
	require.NoError(t, err)

	var secondResp createCartItemResponseForOrderTest
	err = json.Unmarshal(secondAddRecorder.Body.Bytes(), &secondResp)
	require.NoError(t, err)

	require.Equal(t, firstResp.CartID, secondResp.CartID)
}

func createFrontendSessionIDForCartTest() uuid.UUID {
	return uuid.New()
}
