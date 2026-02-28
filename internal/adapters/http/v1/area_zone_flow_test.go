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

type createAreaResponseForTest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	City string `json:"city"`
}

type createZoneResponseForTest struct {
	ID string `json:"id"`
}

type areaListItemForTest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	City string `json:"city"`
}

type setSessionAreaResponseForTest struct {
	SessionID string `json:"session_id"`
	AreaID    string `json:"area_id"`
}

type deliveryAvailabilityResponseForTest struct {
	Deliverable bool `json:"deliverable"`
}

func Test_AreaZoneFlow_ManualSessionSelection_AndAvailability(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	slug := "restaurant-" + utils.RandomString(6)
	domain := slug + ".localhost"
	nameSeed := utils.RandomString(6)
	merchantID := createMerchantForProductFlow(t, server, slug, domain, "restaurant")
	createSubscriptionForProductFlow(t, server, merchantID, domain, "active")
	branchID := createBranchForProductFlow(t, server, merchantID, domain, "RSTAZ01", 24.9000, 67.1200)

	areaBlock1ID := createAreaForTest(t, server, fmt.Sprintf(`{"name":"Gulistan-e-Jauhar Block 1 %s","city":"Karachi","polygon":[{"lat":24.9209,"lng":67.1312},{"lat":24.9209,"lng":67.1380},{"lat":24.9150,"lng":67.1380},{"lat":24.9150,"lng":67.1312}]}`, nameSeed))
	areaBlock2ID := createAreaForTest(t, server, fmt.Sprintf(`{"name":"Gulistan-e-Jauhar Block 2 %s","city":"Karachi","polygon":[{"lat":24.9150,"lng":67.1380},{"lat":24.9150,"lng":67.1458},{"lat":24.9082,"lng":67.1458},{"lat":24.9082,"lng":67.1380}]}`, nameSeed))

	zoneID := createZoneForTest(t, server, domain, fmt.Sprintf(`{"name":"Jauhar %s","city":"Karachi","area_ids":["%s","%s"]}`, nameSeed, areaBlock1ID, areaBlock2ID))
	assignBranchZonesForTest(t, server, domain, branchID, fmt.Sprintf(`{"zone_ids":["%s"]}`, zoneID), http.StatusOK)

	areas := listAreasForTest(t, server, "Karachi")
	require.GreaterOrEqual(t, len(areas), 2)

	sessionID := uuid.NewString()
	setResult := setSessionAreaForTest(t, server, domain, sessionID, fmt.Sprintf(`{"area_id":"%s"}`, areaBlock2ID), http.StatusOK)
	require.Equal(t, sessionID, setResult.SessionID)
	require.Equal(t, areaBlock2ID, setResult.AreaID)

	availability := checkDeliveryAvailabilityForTest(t, server, domain, fmt.Sprintf(`{"session_id":"%s"}`, sessionID), http.StatusOK)
	require.True(t, availability.Deliverable)
}

func Test_AreaZoneFlow_CoordinatesResolution_OutsideArea_AndFalseAvailability(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	slug := "restaurant-" + utils.RandomString(6)
	domain := slug + ".localhost"
	nameSeed := utils.RandomString(6)
	merchantID := createMerchantForProductFlow(t, server, slug, domain, "restaurant")
	createSubscriptionForProductFlow(t, server, merchantID, domain, "active")
	branchID := createBranchForProductFlow(t, server, merchantID, domain, "RSTAZ02", 24.9000, 67.1200)

	areaBlock1ID := createAreaForTest(t, server, fmt.Sprintf(`{"name":"Gulistan-e-Jauhar Block 1 %s","city":"Karachi","polygon":[{"lat":24.9209,"lng":67.1312},{"lat":24.9209,"lng":67.1380},{"lat":24.9150,"lng":67.1380},{"lat":24.9150,"lng":67.1312}]}`, nameSeed))
	zoneID := createZoneForTest(t, server, domain, fmt.Sprintf(`{"name":"Jauhar %s","city":"Karachi","area_ids":["%s"]}`, nameSeed, areaBlock1ID))
	assignBranchZonesForTest(t, server, domain, branchID, fmt.Sprintf(`{"zone_ids":["%s"]}`, zoneID), http.StatusOK)

	sessionInside := uuid.NewString()
	_ = setSessionAreaForTest(t, server, domain, sessionInside, `{"coordinates":{"lat":24.9180,"lng":67.1340}}`, http.StatusOK)
	insideAvailability := checkDeliveryAvailabilityForTest(t, server, domain, fmt.Sprintf(`{"session_id":"%s"}`, sessionInside), http.StatusOK)
	require.True(t, insideAvailability.Deliverable)

	sessionOutside := uuid.NewString()
	_ = setSessionAreaForTest(t, server, domain, sessionOutside, `{"coordinates":{"lat":24.8000,"lng":67.0000}}`, http.StatusUnprocessableEntity)

	areaOutsideID := createAreaForTest(t, server, fmt.Sprintf(`{"name":"North Nazimabad %s","city":"Karachi","polygon":[{"lat":24.9500,"lng":67.0300},{"lat":24.9500,"lng":67.0400},{"lat":24.9400,"lng":67.0400},{"lat":24.9400,"lng":67.0300}]}`, nameSeed))
	sessionManualOutside := uuid.NewString()
	_ = setSessionAreaForTest(t, server, domain, sessionManualOutside, fmt.Sprintf(`{"area_id":"%s"}`, areaOutsideID), http.StatusOK)
	outsideAvailability := checkDeliveryAvailabilityForTest(t, server, domain, fmt.Sprintf(`{"session_id":"%s"}`, sessionManualOutside), http.StatusOK)
	require.False(t, outsideAvailability.Deliverable)
}

func createAreaForTest(t *testing.T, server *HTTPAdapter, body string) string {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, "/api/v1/admin/areas", bytes.NewBufferString(body))
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, http.StatusCreated, recorder.Code)

	var response createAreaResponseForTest
	err = json.NewDecoder(recorder.Body).Decode(&response)
	require.NoError(t, err)
	require.NotEmpty(t, response.ID)

	return response.ID
}

func createZoneForTest(t *testing.T, server *HTTPAdapter, host string, body string) string {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, "/api/v1/admin/zones", bytes.NewBufferString(body))
	require.NoError(t, err)
	req.Host = host

	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, http.StatusCreated, recorder.Code)

	var response createZoneResponseForTest
	err = json.NewDecoder(recorder.Body).Decode(&response)
	require.NoError(t, err)
	require.NotEmpty(t, response.ID)

	return response.ID
}

func assignBranchZonesForTest(t *testing.T, server *HTTPAdapter, host string, branchID string, body string, expectedCode int) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/admin/branches/%s/service-zones", branchID), bytes.NewBufferString(body))
	require.NoError(t, err)
	req.Host = host

	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, expectedCode, recorder.Code)
}

func listAreasForTest(t *testing.T, server *HTTPAdapter, city string) []areaListItemForTest {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/admin/areas?city=%s", city), nil)
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, http.StatusOK, recorder.Code)

	var response []areaListItemForTest
	err = json.NewDecoder(recorder.Body).Decode(&response)
	require.NoError(t, err)

	return response
}

func setSessionAreaForTest(t *testing.T, server *HTTPAdapter, host string, sessionID string, body string, expectedCode int) setSessionAreaResponseForTest {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/owner/sessions/%s/area", sessionID), bytes.NewBufferString(body))
	require.NoError(t, err)
	req.Host = host

	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, expectedCode, recorder.Code)

	if expectedCode != http.StatusOK {
		return setSessionAreaResponseForTest{}
	}

	var response setSessionAreaResponseForTest
	err = json.NewDecoder(recorder.Body).Decode(&response)
	require.NoError(t, err)

	return response
}

func checkDeliveryAvailabilityForTest(t *testing.T, server *HTTPAdapter, host string, body string, expectedCode int) deliveryAvailabilityResponseForTest {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, "/api/v1/owner/delivery-availability", bytes.NewBufferString(body))
	require.NoError(t, err)
	req.Host = host

	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, req)
	require.Equal(t, expectedCode, recorder.Code)

	var response deliveryAvailabilityResponseForTest
	err = json.NewDecoder(recorder.Body).Decode(&response)
	require.NoError(t, err)

	return response
}
