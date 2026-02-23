package token

import (
	"net/http"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
	"github.com/stretchr/testify/require"
)

const testJWTKey = "01234567890123456789012345678901"

func TestJWTMakerCreateAndVerifyToken(t *testing.T) {
	maker, err := NewJWTMaker(testJWTKey)
	require.NoError(t, err)

	merchantID := uuid.New()
	merchantSlug := "bakery-a"
	subscriptionStatus := "active"
	email := "john@example.com"
	role := "employee"
	duration := time.Minute

	tokenString, createdPayload, createErr := maker.CreateToken(merchantID, merchantSlug, subscriptionStatus, email, role, duration)
	require.Nil(t, createErr)
	require.NotEmpty(t, tokenString)
	require.NotNil(t, createdPayload)

	verifiedPayload, verifyErr := maker.VerifyToken(tokenString)
	require.Nil(t, verifyErr)
	require.NotNil(t, verifiedPayload)
	require.Equal(t, createdPayload.ID, verifiedPayload.ID)
	require.Equal(t, merchantID, verifiedPayload.MerchantID)
	require.Equal(t, merchantSlug, verifiedPayload.MerchantSlug)
	require.Equal(t, subscriptionStatus, verifiedPayload.SubscriptionStatus)
	require.Equal(t, email, verifiedPayload.Email)
	require.Equal(t, role, verifiedPayload.Role)
	require.WithinDuration(t, createdPayload.IssuedAt, verifiedPayload.IssuedAt, time.Second)
	require.WithinDuration(t, createdPayload.ExpiredAt, verifiedPayload.ExpiredAt, time.Second)
}

func TestJWTMakerVerifyTokenExpired(t *testing.T) {
	maker, err := NewJWTMaker(testJWTKey)
	require.NoError(t, err)

	tokenString, _, createErr := maker.CreateToken(uuid.New(), "bakery-a", "active", "john@example.com", "employee", -time.Minute)
	require.Nil(t, createErr)
	require.NotEmpty(t, tokenString)

	verifiedPayload, verifyErr := maker.VerifyToken(tokenString)
	require.Nil(t, verifiedPayload)
	require.NotNil(t, verifyErr)
	require.Equal(t, http.StatusUnauthorized, verifyErr.HTTPCode)
	require.Equal(t, domainerr.ExpiredToken, verifyErr.HTTPErrorBody.Code)
}

func TestJWTMakerVerifyTokenRejectsNonHMACSigningMethod(t *testing.T) {
	maker, err := NewJWTMaker(testJWTKey)
	require.NoError(t, err)

	claims := jwtClaims{
		ID:                 uuid.NewString(),
		MerchantID:         uuid.NewString(),
		MerchantSlug:       "bakery-a",
		SubscriptionStatus: "active",
		Email:              "john@example.com",
		Role:               "employee",
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
			Subject:   "john@example.com",
		},
	}

	noneToken := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	signedNoneToken, signErr := noneToken.SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, signErr)

	verifiedPayload, verifyErr := maker.VerifyToken(signedNoneToken)
	require.Nil(t, verifiedPayload)
	require.NotNil(t, verifyErr)
	require.Equal(t, http.StatusUnauthorized, verifyErr.HTTPCode)
	require.Equal(t, domainerr.UnauthorizedError, verifyErr.HTTPErrorBody.Code)
}
