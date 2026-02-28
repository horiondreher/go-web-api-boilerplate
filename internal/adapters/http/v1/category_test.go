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

type categoryResponseForTest struct {
	ID         uuid.UUID `json:"id"`
	MerchantID uuid.UUID `json:"merchant_id"`
	Name       string    `json:"name"`
}

func Test_Admin_Category_CRUD_Flow(t *testing.T) {
	server, err := NewHTTPAdapter(testUserService)
	require.NoError(t, err)

	slug := "cat-" + utils.RandomString(6)
	domain := slug + ".localhost"
	merchantID := createMerchantForProductFlow(t, server, slug, domain, "bakery")
	createSubscriptionForProductFlow(t, server, merchantID, domain, "active")

	createReq, err := http.NewRequest(http.MethodPost, "/api/v1/admin/categories", bytes.NewBufferString(`{"name":"Cakes"}`))
	require.NoError(t, err)
	createReq.Host = domain

	createRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(createRecorder, createReq)
	require.Equal(t, http.StatusCreated, createRecorder.Code)

	var created categoryResponseForTest
	err = json.NewDecoder(createRecorder.Body).Decode(&created)
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, created.ID)
	require.Equal(t, uuid.MustParse(merchantID), created.MerchantID)
	require.Equal(t, "cakes", created.Name)

	listReq, err := http.NewRequest(http.MethodGet, "/api/v1/admin/categories", nil)
	require.NoError(t, err)
	listReq.Host = domain

	listRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(listRecorder, listReq)
	require.Equal(t, http.StatusOK, listRecorder.Code)

	var categories []categoryResponseForTest
	err = json.NewDecoder(listRecorder.Body).Decode(&categories)
	require.NoError(t, err)
	require.NotEmpty(t, categories)

	updateReq, err := http.NewRequest(http.MethodPatch, fmt.Sprintf("/api/v1/admin/categories/%s", created.ID), bytes.NewBufferString(`{"name":"Pastries"}`))
	require.NoError(t, err)
	updateReq.Host = domain

	updateRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(updateRecorder, updateReq)
	require.Equal(t, http.StatusOK, updateRecorder.Code)

	var updated categoryResponseForTest
	err = json.NewDecoder(updateRecorder.Body).Decode(&updated)
	require.NoError(t, err)
	require.Equal(t, created.ID, updated.ID)
	require.Equal(t, "pastries", updated.Name)

	accessToken := createAccessTokenForMerchantTest(t, server, domain)
	_ = createProductForProductFlow(t, server, domain, accessToken, `{"name":"Chocolate Croissant","category":"pastries","sku":"CAT-PROD-001","base_price":550}`, http.StatusCreated)

	deleteLinkedReq, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("/api/v1/admin/categories/%s", updated.ID), nil)
	require.NoError(t, err)
	deleteLinkedReq.Host = domain

	deleteLinkedRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(deleteLinkedRecorder, deleteLinkedReq)
	require.Equal(t, http.StatusUnprocessableEntity, deleteLinkedRecorder.Code)

	createUnusedReq, err := http.NewRequest(http.MethodPost, "/api/v1/admin/categories", bytes.NewBufferString(`{"name":"unused"}`))
	require.NoError(t, err)
	createUnusedReq.Host = domain

	createUnusedRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(createUnusedRecorder, createUnusedReq)
	require.Equal(t, http.StatusCreated, createUnusedRecorder.Code)

	var unused categoryResponseForTest
	err = json.NewDecoder(createUnusedRecorder.Body).Decode(&unused)
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, unused.ID)

	deleteReq, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("/api/v1/admin/categories/%s", unused.ID), nil)
	require.NoError(t, err)
	deleteReq.Host = domain

	deleteRecorder := httptest.NewRecorder()
	server.router.ServeHTTP(deleteRecorder, deleteReq)
	require.Equal(t, http.StatusOK, deleteRecorder.Code)
}
