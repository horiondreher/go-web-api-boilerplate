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

type createOrderResponseForTest struct {
	ID    uuid.UUID `json:"id"`
	Total int64     `json:"total"`
}

type createCartItemResponseForOrderTest struct {
	CartID uuid.UUID `json:"cart_id"`
}

func Test_Order_CreateAndTransition_Flow(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	restaurantSlug := "restaurant-" + utils.RandomString(6)
	restaurantDomain := restaurantSlug + ".localhost"
	restaurantID := createMerchantForProductFlow(t, server, restaurantSlug, restaurantDomain, "restaurant")
	createSubscriptionForProductFlow(t, server, restaurantID, restaurantDomain, "active")
	branchID := createBranchForProductFlow(t, server, restaurantID, restaurantDomain, "RSTBR01", 24.8607, 67.0011)
	restaurantAccessToken := createAccessTokenForMerchantTest(t, server, restaurantDomain)
	createDeliveryAreaForTest(t, server, restaurantDomain, branchID, `{"name":"Clifton","city":"Karachi","zones":[{"lat":24.8180,"lng":67.0270},{"lat":24.8180,"lng":67.0340},{"lat":24.8100,"lng":67.0340},{"lat":24.8100,"lng":67.0270}]}`, http.StatusCreated)

	productID := createProductForProductFlow(t, server, restaurantDomain, restaurantAccessToken, `{"name":"Chicken Chowmein","sku":"RST-ORD-001","base_price":1200}`, http.StatusCreated)
	seedInventoryForOrderTest(t, server, restaurantDomain, restaurantAccessToken, productID, 20)

	sessionID := createFrontendSessionIDForCartTest()
	cartID := addItemAndGetCartIDForOrderTest(t, server, restaurantDomain, restaurantAccessToken, sessionID, productID, 2)

	orderID, _ := createOrderForOrderTest(t, server, restaurantDomain, restaurantAccessToken, fmt.Sprintf(`{"cart_id":"%s","payment_method_id":"cash","fulfillment_type":"delivery","location":{"address_line":"Clifton Block 5","city":"Karachi","lat":24.8138,"lng":67.0306}}`, cartID), http.StatusCreated)

	patchOrderStatusForOrderTest(t, server, restaurantDomain, restaurantAccessToken, orderID, "confirmed", http.StatusOK)
	patchOrderStatusForOrderTest(t, server, restaurantDomain, restaurantAccessToken, orderID, "out_for_delivery", http.StatusOK)
	patchOrderStatusForOrderTest(t, server, restaurantDomain, restaurantAccessToken, orderID, "completed", http.StatusOK)
	patchOrderStatusForOrderTest(t, server, restaurantDomain, restaurantAccessToken, orderID, "completed", http.StatusUnprocessableEntity)

	secondCartID := addItemAndGetCartIDForOrderTest(t, server, restaurantDomain, restaurantAccessToken, sessionID, productID, 1)
	secondOrderID, _ := createOrderForOrderTest(t, server, restaurantDomain, restaurantAccessToken, fmt.Sprintf(`{"cart_id":"%s","payment_method_id":"cash","fulfillment_type":"pickup"}`, secondCartID), http.StatusCreated)
	patchOrderStatusForOrderTest(t, server, restaurantDomain, restaurantAccessToken, secondOrderID, "refunded", http.StatusUnprocessableEntity)
}

func Test_Order_Create_ValidationAndMerchantIsolation(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	restaurantSlug := "restaurant-" + utils.RandomString(6)
	restaurantDomain := restaurantSlug + ".localhost"
	restaurantID := createMerchantForProductFlow(t, server, restaurantSlug, restaurantDomain, "restaurant")
	createSubscriptionForProductFlow(t, server, restaurantID, restaurantDomain, "active")
	createBranchForProductFlow(t, server, restaurantID, restaurantDomain, "RSTBR02", 24.8607, 67.0011)
	restaurantAccessToken := createAccessTokenForMerchantTest(t, server, restaurantDomain)

	bakerySlug := "bakery-" + utils.RandomString(6)
	bakeryDomain := bakerySlug + ".localhost"
	bakeryID := createMerchantForProductFlow(t, server, bakerySlug, bakeryDomain, "bakery")
	createSubscriptionForProductFlow(t, server, bakeryID, bakeryDomain, "active")
	bakeryAccessToken := createAccessTokenForMerchantTest(t, server, bakeryDomain)

	productID := createProductForProductFlow(t, server, restaurantDomain, restaurantAccessToken, `{"name":"Zinger Burger","sku":"RST-ORD-002","base_price":900}`, http.StatusCreated)
	seedInventoryForOrderTest(t, server, restaurantDomain, restaurantAccessToken, productID, 10)

	sessionID := createFrontendSessionIDForCartTest()
	cartID := addItemAndGetCartIDForOrderTest(t, server, restaurantDomain, restaurantAccessToken, sessionID, productID, 1)

	_, _ = createOrderForOrderTest(t, server, restaurantDomain, restaurantAccessToken, fmt.Sprintf(`{"cart_id":"%s","payment_method_id":"cash","fulfillment_type":"dinein"}`, cartID), http.StatusUnprocessableEntity)
	_, _ = createOrderForOrderTest(t, server, restaurantDomain, restaurantAccessToken, fmt.Sprintf(`{"cart_id":"%s","payment_method_id":"cash","fulfillment_type":"delivery"}`, cartID), http.StatusUnprocessableEntity)
	_, _ = createOrderForOrderTest(t, server, restaurantDomain, restaurantAccessToken, fmt.Sprintf(`{"cart_id":"%s","payment_method_id":"cash","fulfillment_type":"delivery","location":{"address_line":"Unknown Area","city":"Karachi","lat":25.8,"lng":66.5}}`, cartID), http.StatusUnprocessableEntity)
	_, _ = createOrderForOrderTest(t, server, bakeryDomain, bakeryAccessToken, fmt.Sprintf(`{"cart_id":"%s","payment_method_id":"cash","fulfillment_type":"pickup"}`, cartID), http.StatusUnauthorized)
}

func Test_Order_Create_GuestWithoutJWT(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	restaurantSlug := "restaurant-" + utils.RandomString(6)
	restaurantDomain := restaurantSlug + ".localhost"
	restaurantID := createMerchantForProductFlow(t, server, restaurantSlug, restaurantDomain, "restaurant")
	createSubscriptionForProductFlow(t, server, restaurantID, restaurantDomain, "active")
	createBranchForProductFlow(t, server, restaurantID, restaurantDomain, "RSTBR03", 24.8607, 67.0011)
	restaurantAccessToken := createAccessTokenForMerchantTest(t, server, restaurantDomain)

	productID := createProductForProductFlow(t, server, restaurantDomain, restaurantAccessToken, `{"name":"Guest Chowmein","sku":"GST-ORD-001","base_price":1100}`, http.StatusCreated)
	seedInventoryForOrderTest(t, server, restaurantDomain, restaurantAccessToken, productID, 10)

	sessionID := createFrontendSessionIDForCartTest()
	cartID := addItemAndGetCartIDForOrderTest(t, server, restaurantDomain, "", sessionID, productID, 2)

	orderID, total := createOrderForOrderTest(t, server, restaurantDomain, "", fmt.Sprintf(`{"cart_id":"%s","payment_method_id":"cash","fulfillment_type":"pickup"}`, cartID), http.StatusCreated)
	require.NotEqual(t, uuid.Nil, orderID)
	require.Greater(t, total, int64(0))
}

func Test_Order_Create_DeliveryUsesPolygonZones_WhenConfigured(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	restaurantSlug := "restaurant-" + utils.RandomString(6)
	restaurantDomain := restaurantSlug + ".localhost"
	restaurantID := createMerchantForProductFlow(t, server, restaurantSlug, restaurantDomain, "restaurant")
	createSubscriptionForProductFlow(t, server, restaurantID, restaurantDomain, "active")
	branchID := createBranchForProductFlow(t, server, restaurantID, restaurantDomain, "RSTBR04", 24.8607, 67.0011)
	restaurantAccessToken := createAccessTokenForMerchantTest(t, server, restaurantDomain)

	createDeliveryAreaForTest(t, server, restaurantDomain, branchID, `{"name":"Jauhar Zone","city":"Karachi","zones":[{"lat":24.8720,"lng":67.0180},{"lat":24.8720,"lng":67.0220},{"lat":24.8680,"lng":67.0220},{"lat":24.8680,"lng":67.0180}]}`, http.StatusCreated)

	productID := createProductForProductFlow(t, server, restaurantDomain, restaurantAccessToken, `{"name":"Zone Burger","sku":"RST-ORD-003","base_price":1000}`, http.StatusCreated)
	seedInventoryForOrderTest(t, server, restaurantDomain, restaurantAccessToken, productID, 20)

	insideSessionID := createFrontendSessionIDForCartTest()
	insideCartID := addItemAndGetCartIDForOrderTest(t, server, restaurantDomain, "", insideSessionID, productID, 1)
	_, _ = createOrderForOrderTest(t, server, restaurantDomain, "", fmt.Sprintf(`{"cart_id":"%s","payment_method_id":"cash","fulfillment_type":"delivery","location":{"address_line":"Inside Zone","city":"Karachi","lat":24.8700,"lng":67.0200}}`, insideCartID), http.StatusCreated)

	outsideSessionID := createFrontendSessionIDForCartTest()
	outsideCartID := addItemAndGetCartIDForOrderTest(t, server, restaurantDomain, "", outsideSessionID, productID, 1)
	_, _ = createOrderForOrderTest(t, server, restaurantDomain, "", fmt.Sprintf(`{"cart_id":"%s","payment_method_id":"cash","fulfillment_type":"delivery","location":{"address_line":"Outside Zone","city":"Karachi","lat":24.8650,"lng":67.0100}}`, outsideCartID), http.StatusUnprocessableEntity)
}

func Test_Order_Create_DeliveryChecksAcrossAllKarachiZones(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	restaurantSlug := "restaurant-" + utils.RandomString(6)
	restaurantDomain := restaurantSlug + ".localhost"
	restaurantID := createMerchantForProductFlow(t, server, restaurantSlug, restaurantDomain, "restaurant")
	createSubscriptionForProductFlow(t, server, restaurantID, restaurantDomain, "active")
	branchID := createBranchForProductFlow(t, server, restaurantID, restaurantDomain, "RSTBR05", 24.8607, 67.0011)
	restaurantAccessToken := createAccessTokenForMerchantTest(t, server, restaurantDomain)

	createDeliveryAreaForTest(t, server, restaurantDomain, branchID, `{"name":"Jauhar","city":"Karachi","zones":[{"lat":24.9209,"lng":67.1312},{"lat":24.9209,"lng":67.1458},{"lat":24.9082,"lng":67.1458},{"lat":24.9082,"lng":67.1312}]}`, http.StatusCreated)
	createDeliveryAreaForTest(t, server, restaurantDomain, branchID, `{"name":"PECHS","city":"Karachi","zones":[{"lat":24.8700,"lng":67.0200},{"lat":24.8700,"lng":67.0250},{"lat":24.8660,"lng":67.0250},{"lat":24.8660,"lng":67.0200}]}`, http.StatusCreated)

	productID := createProductForProductFlow(t, server, restaurantDomain, restaurantAccessToken, `{"name":"Karachi Club Sandwich","sku":"RST-ORD-004","base_price":1250}`, http.StatusCreated)
	seedInventoryForOrderTest(t, server, restaurantDomain, restaurantAccessToken, productID, 20)

	insideSecondZoneSession := createFrontendSessionIDForCartTest()
	insideSecondZoneCartID := addItemAndGetCartIDForOrderTest(t, server, restaurantDomain, "", insideSecondZoneSession, productID, 1)
	_, _ = createOrderForOrderTest(t, server, restaurantDomain, "", fmt.Sprintf(`{"cart_id":"%s","payment_method_id":"cash","fulfillment_type":"delivery","location":{"address_line":"PECHS Karachi","city":"Karachi","lat":24.8685,"lng":67.0220}}`, insideSecondZoneCartID), http.StatusCreated)

	outsideAllZonesSession := createFrontendSessionIDForCartTest()
	outsideAllZonesCartID := addItemAndGetCartIDForOrderTest(t, server, restaurantDomain, "", outsideAllZonesSession, productID, 1)
	_, _ = createOrderForOrderTest(t, server, restaurantDomain, "", fmt.Sprintf(`{"cart_id":"%s","payment_method_id":"cash","fulfillment_type":"delivery","location":{"address_line":"Outside All Karachi Zones","city":"Karachi","lat":24.8900,"lng":67.0700}}`, outsideAllZonesCartID), http.StatusUnprocessableEntity)
}

func seedInventoryForOrderTest(t *testing.T, server *HTTPAdapter, host string, accessToken string, productID string, inStock int32) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/owner/inventory/%s", productID), bytes.NewBufferString(fmt.Sprintf(`{"in_stock":%d}`, inStock)))
	require.NoError(t, err)
	req.Host = host
	setBearerToken(req, accessToken)
	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, http.StatusOK, recorder.Code)
}

func addItemAndGetCartIDForOrderTest(t *testing.T, server *HTTPAdapter, host string, accessToken string, sessionID uuid.UUID, productID string, quantity int32) uuid.UUID {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, "/api/v1/owner/cart/items", bytes.NewBufferString(fmt.Sprintf(`{"session_id":"%s","product_id":"%s","quantity":%d,"vat_percent":15}`, sessionID, productID, quantity)))
	require.NoError(t, err)
	req.Host = host
	if accessToken != "" {
		setBearerToken(req, accessToken)
	}
	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, http.StatusOK, recorder.Code)

	var response createCartItemResponseForOrderTest
	err = json.NewDecoder(recorder.Body).Decode(&response)
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, response.CartID)

	return response.CartID
}

func createOrderForOrderTest(t *testing.T, server *HTTPAdapter, host string, accessToken string, body string, expectedCode int) (uuid.UUID, int64) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, "/api/v1/owner/orders", bytes.NewBufferString(body))
	require.NoError(t, err)
	req.Host = host
	if accessToken != "" {
		setBearerToken(req, accessToken)
	}
	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, expectedCode, recorder.Code)

	if expectedCode != http.StatusCreated {
		return uuid.Nil, 0
	}

	var response createOrderResponseForTest
	err = json.NewDecoder(recorder.Body).Decode(&response)
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, response.ID)

	return response.ID, response.Total
}

func patchOrderStatusForOrderTest(t *testing.T, server *HTTPAdapter, host string, accessToken string, orderID uuid.UUID, status string, expectedCode int) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPatch, fmt.Sprintf("/api/v1/owner/orders/%s/status", orderID), bytes.NewBufferString(fmt.Sprintf(`{"status":"%s"}`, status)))
	require.NoError(t, err)
	req.Host = host
	setBearerToken(req, accessToken)
	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, expectedCode, recorder.Code)
}
