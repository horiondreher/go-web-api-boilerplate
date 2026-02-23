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

type loginResponseForMerchantTest struct {
	Email       string `json:"email"`
	AccessToken string `json:"access_token"`
}

type createMerchantResponseForTest struct {
	ID string `json:"id"`
}

type createBranchResponseForTest struct {
	ID         string  `json:"id"`
	MerchantID string  `json:"merchant_id"`
	Name       string  `json:"name"`
	Code       string  `json:"code"`
	Address    string  `json:"address"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
}

func Test_Merchant_Create_Success(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	slug := "merchant-" + utils.RandomString(6)
	domain := slug + ".localhost"
	body := fmt.Sprintf(`{"name":"%s","slug":"%s","type":"bakery","domain":"%s"}`, slug, slug, domain)

	req, err := http.NewRequest(http.MethodPost, "/api/v1/admin/merchants", bytes.NewBufferString(body))
	require.NoError(t, err)
	req.Host = "platform.localhost"

	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusCreated, recorder.Code)
}

func Test_Merchant_Isolation_CrossMerchantAccessDenied(t *testing.T) {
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

	productID := createProductForProductFlow(t, server, restaurantDomain, restaurantAccessToken, `{"name":"Chicken Karahi","sku":"RST-CRS-001","base_price":1599}`, http.StatusCreated)

	crossMerchantReq, err := http.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/owner/inventory/%s", productID), bytes.NewBufferString(`{"in_stock":5}`))
	require.NoError(t, err)
	crossMerchantReq.Host = bakeryDomain
	setBearerToken(crossMerchantReq, bakeryAccessToken)

	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, crossMerchantReq)
	require.Equal(t, http.StatusUnauthorized, recorder.Code)
}

func Test_Merchant_Subscription_Branch_TDDMatrix(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	slug := "merchant-" + utils.RandomString(6)
	domain := slug + ".localhost"
	merchantBody := fmt.Sprintf(`{"name":"%s","slug":"%s","type":"bakery","domain":"%s"}`, slug, slug, domain)

	merchantReq, err := http.NewRequest(http.MethodPost, "/api/v1/admin/merchants", bytes.NewBufferString(merchantBody))
	require.NoError(t, err)
	merchantReq.Host = "platform.localhost"

	merchantRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(merchantRecorder, merchantReq)
	require.Equal(t, http.StatusCreated, merchantRecorder.Code)

	var merchantRes createMerchantResponseForTest
	err = json.NewDecoder(merchantRecorder.Body).Decode(&merchantRes)
	require.NoError(t, err)
	require.NotEmpty(t, merchantRes.ID)

	duplicateReq, err := http.NewRequest(http.MethodPost, "/api/v1/admin/merchants", bytes.NewBufferString(fmt.Sprintf(`{"name":"dup-%s","slug":"dup-%s","type":"bakery","domain":"%s"}`, slug, slug, domain)))
	require.NoError(t, err)
	duplicateReq.Host = "platform.localhost"

	duplicateRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(duplicateRecorder, duplicateReq)
	require.Equal(t, http.StatusConflict, duplicateRecorder.Code)

	branchReq, err := http.NewRequest(http.MethodPost, "/api/v1/admin/branches", bytes.NewBufferString(fmt.Sprintf(`{"merchant_id":"%s","name":"Main Branch","code":"BR001","address":"221B Main Street, Karachi","latitude":24.8607,"longitude":67.0011}`, merchantRes.ID)))
	require.NoError(t, err)
	branchReq.Host = domain

	branchRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(branchRecorder, branchReq)
	require.Equal(t, http.StatusCreated, branchRecorder.Code)

	var branchRes createBranchResponseForTest
	err = json.NewDecoder(branchRecorder.Body).Decode(&branchRes)
	require.NoError(t, err)
	require.Equal(t, "221B Main Street, Karachi", branchRes.Address)
	require.Equal(t, 24.8607, branchRes.Latitude)
	require.Equal(t, 67.0011, branchRes.Longitude)

	branchDuplicateReq, err := http.NewRequest(http.MethodPost, "/api/v1/admin/branches", bytes.NewBufferString(fmt.Sprintf(`{"merchant_id":"%s","name":"Second Branch","code":"BR001","address":"Second Street, Karachi","latitude":24.8610,"longitude":67.0020}`, merchantRes.ID)))
	require.NoError(t, err)
	branchDuplicateReq.Host = domain

	branchDuplicateRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(branchDuplicateRecorder, branchDuplicateReq)
	require.Equal(t, http.StatusConflict, branchDuplicateRecorder.Code)

	subscriptionReq, err := http.NewRequest(http.MethodPost, "/api/v1/admin/subscriptions", bytes.NewBufferString(fmt.Sprintf(`{"merchant_id":"%s","plan":"starter","status":"active"}`, merchantRes.ID)))
	require.NoError(t, err)
	subscriptionReq.Host = domain

	subscriptionRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(subscriptionRecorder, subscriptionReq)
	require.Equal(t, http.StatusCreated, subscriptionRecorder.Code)

	invalidSubscriptionReq, err := http.NewRequest(http.MethodPost, "/api/v1/admin/subscriptions", bytes.NewBufferString(fmt.Sprintf(`{"merchant_id":"%s","plan":"starter","status":"unknown"}`, merchantRes.ID)))
	require.NoError(t, err)
	invalidSubscriptionReq.Host = domain

	invalidSubscriptionRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(invalidSubscriptionRecorder, invalidSubscriptionReq)
	require.Equal(t, http.StatusUnprocessableEntity, invalidSubscriptionRecorder.Code)
}

func Test_Login_HostMerchantResolution_TDDMatrix(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	bakerySlug := "bakery-" + utils.RandomString(6)
	bakeryDomain := bakerySlug + ".localhost"
	bakeryID := createMerchantForProductFlow(t, server, bakerySlug, bakeryDomain, "bakery")
	createSubscriptionForProductFlow(t, server, bakeryID, bakeryDomain, "active")

	email := utils.RandomEmail()
	password := utils.RandomString(10)
	fullName := utils.RandomString(8)

	createBody := fmt.Sprintf(`{"full_name":"%s","email":"%s","password":"%s"}`, fullName, email, password)
	createReq, err := http.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewBufferString(createBody))
	require.NoError(t, err)
	createReq.Host = bakeryDomain
	createRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(createRecorder, createReq)
	require.Equal(t, http.StatusCreated, createRecorder.Code)

	loginBody := fmt.Sprintf(`{"email":"%s","password":"%s"}`, email, password)

	t.Run("login success by host merchant", func(t *testing.T) {
		req, reqErr := http.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewBufferString(loginBody))
		require.NoError(t, reqErr)
		req.Host = bakeryDomain
		recorder := httptest.NewRecorder()
		server.router.ServeHTTP(recorder, req)
		require.Equal(t, http.StatusOK, recorder.Code)
	})

	t.Run("login unknown host merchant failure", func(t *testing.T) {
		req, reqErr := http.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewBufferString(loginBody))
		require.NoError(t, reqErr)
		req.Host = "unknown.localhost"
		recorder := httptest.NewRecorder()
		server.router.ServeHTTP(recorder, req)
		require.Equal(t, http.StatusUnauthorized, recorder.Code)
	})

	t.Run("login invalid password failure", func(t *testing.T) {
		req, reqErr := http.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewBufferString(fmt.Sprintf(`{"email":"%s","password":"bad-password"}`, email)))
		require.NoError(t, reqErr)
		req.Host = bakeryDomain
		recorder := httptest.NewRecorder()
		server.router.ServeHTTP(recorder, req)
		require.Equal(t, http.StatusUnauthorized, recorder.Code)
	})
}

func Test_Login_TokenContainsMerchantID(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	bakerySlug := "bakery-" + utils.RandomString(6)
	bakeryDomain := bakerySlug + ".localhost"
	bakeryID := createMerchantForProductFlow(t, server, bakerySlug, bakeryDomain, "bakery")
	createSubscriptionForProductFlow(t, server, bakeryID, bakeryDomain, "active")

	fullName := utils.RandomString(8)
	email := utils.RandomEmail()
	password := utils.RandomString(10)

	createBody := fmt.Sprintf(`{"full_name":"%s","email":"%s","password":"%s"}`, fullName, email, password)
	createReq, err := http.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewBufferString(createBody))
	require.NoError(t, err)
	createReq.Host = bakeryDomain

	createRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(createRecorder, createReq)
	require.Equal(t, http.StatusCreated, createRecorder.Code)

	loginBody := fmt.Sprintf(`{"email":"%s","password":"%s"}`, email, password)
	loginReq, err := http.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewBufferString(loginBody))
	require.NoError(t, err)
	loginReq.Host = bakeryDomain

	loginRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(loginRecorder, loginReq)
	require.Equal(t, http.StatusOK, loginRecorder.Code)

	var loginRes loginResponseForMerchantTest
	err = json.NewDecoder(loginRecorder.Body).Decode(&loginRes)
	require.NoError(t, err)
	require.NotEmpty(t, loginRes.AccessToken)
	require.Equal(t, email, loginRes.Email)

	payload, verifyErr := server.tokenMaker.VerifyToken(loginRes.AccessToken)
	require.Nil(t, verifyErr)
	require.Equal(t, email, payload.Email)
	require.Equal(t, "employee", payload.Role)
	require.Equal(t, bakerySlug, payload.MerchantSlug)
	require.Equal(t, uuid.MustParse(bakeryID), payload.MerchantID)
	require.Equal(t, "active", payload.SubscriptionStatus)
}
