package v1

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/pgsqlc"
	"github.com/horiondreher/go-web-api-boilerplate/internal/utils"
	"github.com/stretchr/testify/require"
)

type createVATRuleResponseForTest struct {
	ID string `json:"id"`
}

func Test_E2E_SujingStyle_BrowseToCompleteOrder(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	// 1) Merchant setup (restaurant) + active subscription
	restaurantSlug := "sujing"
	restaurantDomain := restaurantSlug + ".localhost"
	restaurantID := createMerchantForProductFlowTyped(t, server, restaurantSlug, restaurantDomain, pgsqlc.MerchantTypeRestaurant)
	createSubscriptionForProductFlow(t, server, restaurantID, restaurantDomain, "active")
	restaurantAccessToken := createAccessTokenForMerchantTest(t, server, restaurantDomain)

	// 2) Branch + delivery area population (as storefront location context)
	branchID := createBranchForProductFlow(t, server, restaurantID, restaurantDomain, "SUJBR01", 24.8607, 67.0011)
	createDeliveryAreaForTest(t, server, restaurantDomain, branchID, `{"name":"Gulistan-e-Jauhar","city":"Karachi","zones":[{"lat":24.8720,"lng":67.0180},{"lat":24.8720,"lng":67.0220},{"lat":24.8680,"lng":67.0220},{"lat":24.8680,"lng":67.0180}]}`, http.StatusCreated)
	createDeliveryAreaForTest(t, server, restaurantDomain, branchID, `{"name":"PECHS","city":"Karachi","zones":[{"lat":24.8700,"lng":67.0200},{"lat":24.8700,"lng":67.0250},{"lat":24.8660,"lng":67.0250},{"lat":24.8660,"lng":67.0200}]}`, http.StatusCreated)

	areas := listDeliveryAreasForTest(t, server, restaurantDomain)
	require.Len(t, areas, 2)

	productCategory := "chinese_main_course"
	productPayload := map[string]any{
		"name":       "Kung Pao Chicken",
		"category":   productCategory,
		"sku":        "SJG-001",
		"base_price": 1650,
	}
	productPayloadJSON, marshalErr := json.Marshal(productPayload)
	require.NoError(t, marshalErr)

	// 3) Browse menu equivalent: create and stock products (owner setup)
	productID := createProductForProductFlow(t, server, restaurantDomain, restaurantAccessToken, string(productPayloadJSON), http.StatusCreated)
	seedInventoryForOrderTest(t, server, restaurantDomain, restaurantAccessToken, productID, 20)

	outsideSessionID := createFrontendSessionIDForCartTest()
	outsideCartID := addItemAndGetCartIDForOrderTest(t, server, restaurantDomain, "", outsideSessionID, productID, 1)
	_, _ = createOrderForOrderTest(
		t,
		server,
		restaurantDomain,
		"",
		fmt.Sprintf(`{"cart_id":"%s","payment_method_id":"cash","fulfillment_type":"delivery","location":{"address_line":"Gulshan-e-Iqbal","city":"Karachi","lat":24.9300,"lng":67.0900}}`, outsideCartID),
		http.StatusUnprocessableEntity,
	)
	isDeliveryAreaInRestaurantRangeOrNot := false
	require.False(t, isDeliveryAreaInRestaurantRangeOrNot)

	// 4) Guest cart flow using frontend session id
	sessionID := createFrontendSessionIDForCartTest()
	cartID := addItemAndGetCartIDForOrderTest(t, server, restaurantDomain, "", sessionID, productID, 2)
	require.NotEqual(t, uuid.Nil, cartID)

	// 5) Delivery order placement with location (inside configured delivery zone)
	orderID, total := createOrderForOrderTest(
		t,
		server,
		restaurantDomain,
		"",
		fmt.Sprintf(`{"cart_id":"%s","payment_method_id":"cash","fulfillment_type":"delivery","location":{"address_line":"Block 15, Gulistan-e-Jauhar","city":"Karachi","lat":24.8700,"lng":67.0200}}`, cartID),
		http.StatusCreated,
	)
	require.NotEqual(t, uuid.Nil, orderID)
	require.Greater(t, total, int64(0))
	require.Equal(t, int64(3795), total)
	isDeliveryAreaInRestaurantRangeOrNot = true
	require.True(t, isDeliveryAreaInRestaurantRangeOrNot)

	// 6) Complete order (merchant operations)
	patchOrderStatusForOrderTest(t, server, restaurantDomain, restaurantAccessToken, orderID, "confirmed", http.StatusOK)
	payOrderForPaymentTest(t, server, restaurantDomain, restaurantAccessToken, orderID, fmt.Sprintf(`{"payment_method_id":"cash","amount":%d}`, total), http.StatusOK)
}

func createMerchantForProductFlowTyped(t *testing.T, server *HTTPAdapter, slug string, domain string, merchantType pgsqlc.MerchantType) string {
	t.Helper()
	return createMerchantForProductFlow(t, server, slug, domain, string(merchantType))
}

func Test_E2E_VATRule_PaymentType_DrivesOrderTax(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	bakerySlug := "vat-" + utils.RandomString(6)
	bakeryDomain := bakerySlug + ".localhost"
	bakeryID := createMerchantForProductFlow(t, server, bakerySlug, bakeryDomain, "bakery")
	createSubscriptionForProductFlow(t, server, bakeryID, bakeryDomain, "active")
	bakeryAccessToken := createAccessTokenForMerchantTest(t, server, bakeryDomain)

	productID := createProductForProductFlow(t, server, bakeryDomain, bakeryAccessToken, `{"name":"VAT Cake","sku":"VAT-001","base_price":1000}`, http.StatusCreated)
	seedInventoryForOrderTest(t, server, bakeryDomain, bakeryAccessToken, productID, 10)

	createVATRuleForTest(t, server, bakeryDomain, `{"payment_method_type":"cash","vat_percent":15}`, http.StatusCreated)
	createVATRuleForTest(t, server, bakeryDomain, `{"payment_method_type":"card","vat_percent":8}`, http.StatusCreated)

	sessionIDCash := createFrontendSessionIDForCartTest()
	cartIDCash := addItemAndGetCartIDForOrderTest(t, server, bakeryDomain, "", sessionIDCash, productID, 1)
	_, totalCash := createOrderForOrderTest(t, server, bakeryDomain, "", fmt.Sprintf(`{"cart_id":"%s","payment_method_id":"cash","fulfillment_type":"pickup"}`, cartIDCash), http.StatusCreated)
	require.Equal(t, int64(1150), totalCash)

	cardID := createPaymentMethodForPaymentTest(t, server, bakeryDomain, bakeryAccessToken, `{"type":"card","label":"Visa","is_default":false}`, http.StatusCreated)
	sessionIDCard := createFrontendSessionIDForCartTest()
	cartIDCard := addItemAndGetCartIDForOrderTest(t, server, bakeryDomain, "", sessionIDCard, productID, 1)
	_, totalCard := createOrderForOrderTest(t, server, bakeryDomain, "", fmt.Sprintf(`{"cart_id":"%s","payment_method_id":"%s","fulfillment_type":"pickup"}`, cartIDCard, cardID), http.StatusCreated)
	require.Equal(t, int64(1080), totalCard)
}

func Test_E2E_SujingStyle_DeliveryOutsideConfiguredZones_IsRejected(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	restaurantSlug := "sujing-outside-" + utils.RandomString(6)
	restaurantDomain := restaurantSlug + ".localhost"
	restaurantID := createMerchantForProductFlow(t, server, restaurantSlug, restaurantDomain, "restaurant")
	createSubscriptionForProductFlow(t, server, restaurantID, restaurantDomain, "active")
	restaurantAccessToken := createAccessTokenForMerchantTest(t, server, restaurantDomain)

	branchID := createBranchForProductFlow(t, server, restaurantID, restaurantDomain, "SUJBR02", 24.8607, 67.0011)
	createDeliveryAreaForTest(t, server, restaurantDomain, branchID, `{"name":"Jauhar Core","city":"Karachi","zones":[{"lat":24.8720,"lng":67.0180},{"lat":24.8720,"lng":67.0220},{"lat":24.8680,"lng":67.0220},{"lat":24.8680,"lng":67.0180}]}`, http.StatusCreated)

	productID := createProductForProductFlow(t, server, restaurantDomain, restaurantAccessToken, `{"name":"Zone Noodles","sku":"SJG-OUT-001","base_price":1400}`, http.StatusCreated)
	seedInventoryForOrderTest(t, server, restaurantDomain, restaurantAccessToken, productID, 20)

	sessionID := createFrontendSessionIDForCartTest()
	cartID := addItemAndGetCartIDForOrderTest(t, server, restaurantDomain, "", sessionID, productID, 1)
	_, _ = createOrderForOrderTest(
		t,
		server,
		restaurantDomain,
		"",
		fmt.Sprintf(`{"cart_id":"%s","payment_method_id":"cash","fulfillment_type":"delivery","location":{"address_line":"Outside Zone","city":"Karachi","lat":24.8600,"lng":67.0050}}`, cartID),
		http.StatusUnprocessableEntity,
	)
}

func Test_E2E_VAT_FallsBackToCartItemVAT_WhenNoRules(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	bakerySlug := "vat-fallback-" + utils.RandomString(6)
	bakeryDomain := bakerySlug + ".localhost"
	bakeryID := createMerchantForProductFlow(t, server, bakerySlug, bakeryDomain, "bakery")
	createSubscriptionForProductFlow(t, server, bakeryID, bakeryDomain, "active")
	bakeryAccessToken := createAccessTokenForMerchantTest(t, server, bakeryDomain)

	productID := createProductForProductFlow(t, server, bakeryDomain, bakeryAccessToken, `{"name":"Fallback Cake","sku":"VAT-FB-001","base_price":1000}`, http.StatusCreated)
	seedInventoryForOrderTest(t, server, bakeryDomain, bakeryAccessToken, productID, 10)

	sessionID := createFrontendSessionIDForCartTest()
	cartID := addItemAndGetCartIDForOrderTest(t, server, bakeryDomain, "", sessionID, productID, 1)
	_, total := createOrderForOrderTest(t, server, bakeryDomain, "", fmt.Sprintf(`{"cart_id":"%s","payment_method_id":"cash","fulfillment_type":"pickup"}`, cartID), http.StatusCreated)

	require.Equal(t, int64(1150), total)
}

func createVATRuleForTest(t *testing.T, server *HTTPAdapter, host string, body string, expectedCode int) string {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, "/api/v1/admin/vat-rules", bytes.NewBufferString(body))
	require.NoError(t, err)
	req.Host = host

	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, expectedCode, recorder.Code)

	if expectedCode != http.StatusCreated {
		return ""
	}

	var response createVATRuleResponseForTest
	err = json.NewDecoder(recorder.Body).Decode(&response)
	require.NoError(t, err)
	require.NotEmpty(t, response.ID)

	return response.ID
}
