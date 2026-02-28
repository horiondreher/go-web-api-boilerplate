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

type createDeliveryAreaResponseForTest struct {
	ID         string                     `json:"id"`
	MerchantID string                     `json:"merchant_id"`
	BranchID   string                     `json:"branch_id"`
	Name       string                     `json:"name"`
	City       string                     `json:"city"`
	Zones      []deliveryAreaPointForTest `json:"zones"`
}

type deliveryAreaItemForTest struct {
	ID       string                     `json:"id"`
	BranchID string                     `json:"branch_id"`
	Name     string                     `json:"name"`
	City     string                     `json:"city"`
	Zones    []deliveryAreaPointForTest `json:"zones"`
}

type deliveryAreaPointForTest struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

func Test_DeliveryArea_CreateAndList_HostScoped(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	bakerySlug := "bakery-" + utils.RandomString(6)
	bakeryDomain := bakerySlug + ".localhost"
	bakeryID := createMerchantForProductFlow(t, server, bakerySlug, bakeryDomain, "bakery")
	createSubscriptionForProductFlow(t, server, bakeryID, bakeryDomain, "active")
	bakeryBranchID := createBranchForProductFlow(t, server, bakeryID, bakeryDomain, "BKBR01", 24.9000, 67.1200)

	createDeliveryAreaForTest(t, server, bakeryDomain, bakeryBranchID, `{"name":"Gulistan-e-Jauhar","city":"Karachi","zones":[{"lat":24.939,"lng":67.110},{"lat":24.939,"lng":67.130},{"lat":24.925,"lng":67.130},{"lat":24.925,"lng":67.110}]}`, http.StatusCreated)
	createDeliveryAreaForTest(t, server, bakeryDomain, bakeryBranchID, `{"name":"Shahrah-e-Faisal","city":"Karachi","zones":[{"lat":24.920,"lng":67.090},{"lat":24.920,"lng":67.100},{"lat":24.910,"lng":67.100},{"lat":24.910,"lng":67.090}]}`, http.StatusCreated)

	items := listDeliveryAreasForTest(t, server, bakeryDomain)
	require.Len(t, items, 2)
	require.Equal(t, "Karachi", items[0].City)
	require.Equal(t, "Karachi", items[1].City)
	require.Len(t, items[0].Zones, 4)
	require.Len(t, items[1].Zones, 4)

	restaurantSlug := "restaurant-" + utils.RandomString(6)
	restaurantDomain := restaurantSlug + ".localhost"
	restaurantID := createMerchantForProductFlow(t, server, restaurantSlug, restaurantDomain, "restaurant")
	createSubscriptionForProductFlow(t, server, restaurantID, restaurantDomain, "active")
	_ = createBranchForProductFlow(t, server, restaurantID, restaurantDomain, "RSTBR01", 24.8607, 67.0011)

	createDeliveryAreaForTest(t, server, restaurantDomain, bakeryBranchID, `{"name":"Not Allowed","city":"Karachi","zones":[{"lat":24.939,"lng":67.110},{"lat":24.939,"lng":67.130},{"lat":24.925,"lng":67.130},{"lat":24.925,"lng":67.110}]}`, http.StatusUnauthorized)

	restaurantItems := listDeliveryAreasForTest(t, server, restaurantDomain)
	require.Len(t, restaurantItems, 0)
}

func Test_DeliveryArea_List_FilterByCity(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	merchantSlug := "bakery-" + utils.RandomString(6)
	merchantDomain := merchantSlug + ".localhost"
	merchantID := createMerchantForProductFlow(t, server, merchantSlug, merchantDomain, "bakery")
	createSubscriptionForProductFlow(t, server, merchantID, merchantDomain, "active")
	branchID := createBranchForProductFlow(t, server, merchantID, merchantDomain, "BKBR02", 24.9000, 67.1200)

	createDeliveryAreaForTest(t, server, merchantDomain, branchID, `{"name":"Jauhar","city":"Karachi","zones":[{"lat":24.9209,"lng":67.1312},{"lat":24.9209,"lng":67.1458},{"lat":24.9082,"lng":67.1458},{"lat":24.9082,"lng":67.1312}]}`, http.StatusCreated)
	createDeliveryAreaForTest(t, server, merchantDomain, branchID, `{"name":"PECHS","city":"Karachi","zones":[{"lat":24.8700,"lng":67.0200},{"lat":24.8700,"lng":67.0250},{"lat":24.8660,"lng":67.0250},{"lat":24.8660,"lng":67.0200}]}`, http.StatusCreated)
	createDeliveryAreaForTest(t, server, merchantDomain, branchID, `{"name":"DHA","city":"Lahore","zones":[{"lat":31.5000,"lng":74.3500},{"lat":31.5000,"lng":74.3700},{"lat":31.4900,"lng":74.3700},{"lat":31.4900,"lng":74.3500}]}`, http.StatusCreated)

	allAreas := listDeliveryAreasForTest(t, server, merchantDomain)
	require.Len(t, allAreas, 3)

	karachiAreas := listDeliveryAreasByCityForTest(t, server, merchantDomain, "Karachi")
	require.Len(t, karachiAreas, 2)
	for _, area := range karachiAreas {
		require.Equal(t, "Karachi", area.City)
	}
}

func createDeliveryAreaForTest(t *testing.T, server *HTTPAdapter, host string, branchID string, body string, expectedCode int) createDeliveryAreaResponseForTest {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/admin/branches/%s/delivery-areas", branchID), bytes.NewBufferString(body))
	require.NoError(t, err)
	req.Host = host

	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, expectedCode, recorder.Code)

	if expectedCode != http.StatusCreated {
		return createDeliveryAreaResponseForTest{}
	}

	var response createDeliveryAreaResponseForTest
	err = json.NewDecoder(recorder.Body).Decode(&response)
	require.NoError(t, err)
	require.Equal(t, branchID, response.BranchID)
	require.NotEmpty(t, response.ID)
	require.Len(t, response.Zones, 4)

	return response
}

func listDeliveryAreasForTest(t *testing.T, server *HTTPAdapter, host string) []deliveryAreaItemForTest {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, "/api/v1/owner/delivery-areas", nil)
	require.NoError(t, err)
	req.Host = host

	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, http.StatusOK, recorder.Code)

	var response []deliveryAreaItemForTest
	err = json.NewDecoder(recorder.Body).Decode(&response)
	require.NoError(t, err)

	return response
}

func listDeliveryAreasByCityForTest(t *testing.T, server *HTTPAdapter, host string, city string) []deliveryAreaItemForTest {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/owner/delivery-areas?city=%s", city), nil)
	require.NoError(t, err)
	req.Host = host

	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, http.StatusOK, recorder.Code)

	var response []deliveryAreaItemForTest
	err = json.NewDecoder(recorder.Body).Decode(&response)
	require.NoError(t, err)

	return response
}
