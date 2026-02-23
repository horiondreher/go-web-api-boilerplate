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

type createVATRuleResponseForTest struct {
	ID string `json:"id"`
}

func Test_E2E_SujingStyle_BrowseToCompleteOrder(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	// 1) Merchant setup (restaurant) + active subscription
	restaurantSlug := "sujing-" + utils.RandomString(6)
	restaurantDomain := restaurantSlug + ".localhost"
	restaurantID := createMerchantForProductFlow(t, server, restaurantSlug, restaurantDomain, "restaurant")
	createSubscriptionForProductFlow(t, server, restaurantID, restaurantDomain, "active")
	restaurantAccessToken := createAccessTokenForMerchantTest(t, server, restaurantDomain)

	// 2) Branch + delivery area population (as storefront location context)
	branchID := createBranchForProductFlow(t, server, restaurantID, restaurantDomain, "SUJBR01", 24.8607, 67.0011, 8)
	createDeliveryAreaForTest(t, server, restaurantDomain, branchID, `{"name":"Gulistan-e-Jauhar","city":"Karachi","zones":[{"lat":24.8720,"lng":67.0180},{"lat":24.8720,"lng":67.0220},{"lat":24.8680,"lng":67.0220},{"lat":24.8680,"lng":67.0180}]}`, http.StatusCreated)
	createDeliveryAreaForTest(t, server, restaurantDomain, branchID, `{"name":"PECHS","city":"Karachi","zones":[{"lat":24.8700,"lng":67.0200},{"lat":24.8700,"lng":67.0250},{"lat":24.8660,"lng":67.0250},{"lat":24.8660,"lng":67.0200}]}`, http.StatusCreated)

	areas := listDeliveryAreasForTest(t, server, restaurantDomain)
	require.Len(t, areas, 2)

	// 3) Browse menu equivalent: create and stock products (owner setup)
	productID := createProductForProductFlow(t, server, restaurantDomain, restaurantAccessToken, `{"name":"Kung Pao Chicken","sku":"SJG-001","base_price":1650}`, http.StatusCreated)
	seedInventoryForOrderTest(t, server, restaurantDomain, restaurantAccessToken, productID, 20)

	// 4) Guest cart flow using frontend session id
	sessionID := createFrontendSessionIDForCartTest()
	cartID := addItemAndGetCartIDForOrderTest(t, server, restaurantDomain, "", sessionID, productID, 2)
	require.NotEqual(t, uuid.Nil, cartID)

	// 5) Delivery order placement with location (inside branch radius)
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

	// 6) Complete order (merchant operations)
	patchOrderStatusForOrderTest(t, server, restaurantDomain, restaurantAccessToken, orderID, "confirmed", http.StatusOK)
	payOrderForPaymentTest(t, server, restaurantDomain, restaurantAccessToken, orderID, fmt.Sprintf(`{"payment_method_id":"cash","amount":%d}`, total), http.StatusOK)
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
