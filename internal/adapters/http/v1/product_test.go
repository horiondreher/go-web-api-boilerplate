package v1

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/horiondreher/go-web-api-boilerplate/internal/utils"
	"github.com/stretchr/testify/require"
)

type createProductResponseForTest struct {
	ID string `json:"id"`
}

type createBranchResponseForProductTest struct {
	ID string `json:"id"`
}

func Test_Product_Discount_Addon_MerchantAwareFlow(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	bakerySlug := "bakery-" + utils.RandomString(6)
	bakeryDomain := bakerySlug + ".localhost"
	bakeryID := createMerchantForProductFlow(t, server, bakerySlug, bakeryDomain, "bakery")
	createSubscriptionForProductFlow(t, server, bakeryID, bakeryDomain, "active")
	bakeryAccessToken := createAccessTokenForMerchantTest(t, server, bakeryDomain)

	productBody := `{"name":"Chocolate Fudge Cake","sku":"BK-CAKE-001","base_price":1299,"is_preorder":true,"made_to_order":true}`
	productID := createProductForProductFlow(t, server, bakeryDomain, bakeryAccessToken, productBody, http.StatusCreated)

	duplicateBody := `{"name":"Vanilla Cake","sku":"BK-CAKE-001","base_price":1000}`
	createProductForProductFlow(t, server, bakeryDomain, bakeryAccessToken, duplicateBody, http.StatusConflict)

	discountBody := `{"code":"PAK001","name":"Weekend Cake Offer","type":"percentage","value":10,"starts_at":"2026-02-14T00:00:00Z","ends_at":"2026-02-28T23:59:59Z"}`
	discountReq, err := http.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/owner/products/%s/discounts", productID), bytes.NewBufferString(discountBody))
	require.NoError(t, err)
	discountReq.Host = bakeryDomain
	setBearerToken(discountReq, bakeryAccessToken)
	discountRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(discountRecorder, discountReq)
	require.Equal(t, http.StatusCreated, discountRecorder.Code)

	addonBody := `{"name":"Extra Cream","price":199}`
	addonReq, err := http.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/owner/products/%s/addons", productID), bytes.NewBufferString(addonBody))
	require.NoError(t, err)
	addonReq.Host = bakeryDomain
	setBearerToken(addonReq, bakeryAccessToken)
	addonRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(addonRecorder, addonReq)
	require.Equal(t, http.StatusCreated, addonRecorder.Code)

	pharmacySlug := "pharmacy-" + utils.RandomString(6)
	pharmacyDomain := pharmacySlug + ".localhost"
	pharmacyID := createMerchantForProductFlow(t, server, pharmacySlug, pharmacyDomain, "pharmacy")
	createSubscriptionForProductFlow(t, server, pharmacyID, pharmacyDomain, "active")
	pharmacyAccessToken := createAccessTokenForMerchantTest(t, server, pharmacyDomain)

	pharmacyProductBody := `{"name":"Amoxicillin 500mg","sku":"PH-DRUG-001","base_price":499,"requires_prescription":true}`
	pharmacyProductID := createProductForProductFlow(t, server, pharmacyDomain, pharmacyAccessToken, pharmacyProductBody, http.StatusCreated)

	pharmacyAddonReq, err := http.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/owner/products/%s/addons", pharmacyProductID), bytes.NewBufferString(`{"name":"Bundle","price":99}`))
	require.NoError(t, err)
	pharmacyAddonReq.Host = pharmacyDomain
	setBearerToken(pharmacyAddonReq, pharmacyAccessToken)
	pharmacyAddonRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(pharmacyAddonRecorder, pharmacyAddonReq)
	require.Equal(t, http.StatusUnprocessableEntity, pharmacyAddonRecorder.Code)

	restaurantSlug := "restaurant-" + utils.RandomString(6)
	restaurantDomain := restaurantSlug + ".localhost"
	restaurantID := createMerchantForProductFlow(t, server, restaurantSlug, restaurantDomain, "restaurant")
	createSubscriptionForProductFlow(t, server, restaurantID, restaurantDomain, "active")
	restaurantAccessToken := createAccessTokenForMerchantTest(t, server, restaurantDomain)

	restaurantMadeToOrderBody := `{"name":"Chicken Karahi","sku":"RST-KARAHI-001","base_price":1599,"made_to_order":true}`
	createProductForProductFlow(t, server, restaurantDomain, restaurantAccessToken, restaurantMadeToOrderBody, http.StatusUnprocessableEntity)
}

func createMerchantForProductFlow(t *testing.T, server *HTTPAdapter, slug string, domain string, merchantType string) string {
	t.Helper()
	body := fmt.Sprintf(`{"name":"%s","slug":"%s","type":"%s","domain":"%s"}`, slug, slug, merchantType, domain)
	req, err := http.NewRequest(http.MethodPost, "/api/v1/admin/merchants", bytes.NewBufferString(body))
	require.NoError(t, err)
	req.Host = "platform.localhost"
	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, http.StatusCreated, recorder.Code)

	var merchantRes createMerchantResponseForTest
	err = json.NewDecoder(recorder.Body).Decode(&merchantRes)
	require.NoError(t, err)
	require.NotEmpty(t, merchantRes.ID)
	return merchantRes.ID
}

func createSubscriptionForProductFlow(t *testing.T, server *HTTPAdapter, merchantID string, host string, status string) {
	t.Helper()
	body := fmt.Sprintf(`{"merchant_id":"%s","plan":"starter","status":"%s"}`, merchantID, status)
	req, err := http.NewRequest(http.MethodPost, "/api/v1/admin/subscriptions", bytes.NewBufferString(body))
	require.NoError(t, err)
	req.Host = host
	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, http.StatusCreated, recorder.Code)
}

func createBranchForProductFlow(t *testing.T, server *HTTPAdapter, merchantID string, host string, code string, latitude float64, longitude float64, deliveryRadiusKM float64) string {
	t.Helper()
	body := fmt.Sprintf(`{"merchant_id":"%s","name":"%s Branch","code":"%s","address":"%s Street","latitude":%f,"longitude":%f,"delivery_radius_km":%f}`,
		merchantID,
		code,
		code,
		code,
		latitude,
		longitude,
		deliveryRadiusKM,
	)
	req, err := http.NewRequest(http.MethodPost, "/api/v1/admin/branches", bytes.NewBufferString(body))
	require.NoError(t, err)
	req.Host = host
	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, http.StatusCreated, recorder.Code)

	var branchRes createBranchResponseForProductTest
	err = json.NewDecoder(recorder.Body).Decode(&branchRes)
	require.NoError(t, err)
	require.NotEmpty(t, branchRes.ID)

	return branchRes.ID
}

func createProductForProductFlow(t *testing.T, server *HTTPAdapter, host string, accessToken string, body string, expectedCode int) string {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, "/api/v1/owner/products", bytes.NewBufferString(body))
	require.NoError(t, err)
	req.Host = host
	setBearerToken(req, accessToken)
	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, expectedCode, recorder.Code)

	if expectedCode != http.StatusCreated {
		return ""
	}

	var productRes createProductResponseForTest
	err = json.NewDecoder(recorder.Body).Decode(&productRes)
	require.NoError(t, err)
	require.NotEmpty(t, productRes.ID)
	return productRes.ID
}
