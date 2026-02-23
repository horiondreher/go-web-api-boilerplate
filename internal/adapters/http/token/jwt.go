package token

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
)

const minJWTKeySize = 32

type jwtClaims struct {
	ID                 string `json:"id"`
	MerchantID         string `json:"merchant_id"`
	MerchantSlug       string `json:"merchant_slug"`
	SubscriptionStatus string `json:"subscription_status"`
	Email              string `json:"email"`
	Role               string `json:"role"`
	jwt.RegisteredClaims
}

type JWTMaker struct {
	symmetricKey []byte
}

func NewJWTMaker(symmetricKey string) (*JWTMaker, error) {
	if len(symmetricKey) < minJWTKeySize {
		return nil, fmt.Errorf("invalid key size: must be at least %d characters", minJWTKeySize)
	}

	maker := &JWTMaker{
		symmetricKey: []byte(symmetricKey),
	}

	return maker, nil
}

func (maker *JWTMaker) CreateToken(merchantID uuid.UUID, merchantSlug string, subscriptionStatus string, email string, role string, duration time.Duration) (string, *Payload, *domainerr.DomainError) {
	payload, payloadErr := NewPayload(merchantID, merchantSlug, subscriptionStatus, email, role, duration)
	if payloadErr != nil {
		return "", payload, payloadErr
	}

	claims := jwtClaims{
		ID:                 payload.ID.String(),
		MerchantID:         payload.MerchantID.String(),
		MerchantSlug:       payload.MerchantSlug,
		SubscriptionStatus: payload.SubscriptionStatus,
		Email:              payload.Email,
		Role:               payload.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(payload.IssuedAt),
			ExpiresAt: jwt.NewNumericDate(payload.ExpiredAt),
			Subject:   payload.Email,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(maker.symmetricKey)
	if err != nil {
		return signedToken, nil, domainerr.NewInternalError(err)
	}

	return signedToken, payload, nil
}

func (maker *JWTMaker) VerifyToken(token string) (*Payload, *domainerr.DomainError) {
	if maker == nil || maker.symmetricKey == nil {
		return nil, domainerr.NewDomainError(http.StatusInternalServerError, domainerr.UnexpectedError, "internal server error", ErrInvalidInstance)
	}

	claims := &jwtClaims{}
	parsedToken, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		return maker.symmetricKey, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, domainerr.NewDomainError(http.StatusUnauthorized, domainerr.ExpiredToken, "Expired Token", ErrExpiredToken)
		}

		return nil, domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid token", ErrInvalidToken)
	}

	if !parsedToken.Valid {
		return nil, domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid token", ErrInvalidToken)
	}

	tokenID, parseTokenIDErr := uuid.Parse(claims.ID)
	if parseTokenIDErr != nil {
		return nil, domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid token", ErrInvalidToken)
	}

	merchantID, parseMerchantIDErr := uuid.Parse(claims.MerchantID)
	if parseMerchantIDErr != nil {
		return nil, domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid token", ErrInvalidToken)
	}

	if claims.RegisteredClaims.IssuedAt == nil || claims.RegisteredClaims.ExpiresAt == nil {
		return nil, domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid token", ErrInvalidToken)
	}

	payload := &Payload{
		ID:                 tokenID,
		MerchantID:         merchantID,
		MerchantSlug:       claims.MerchantSlug,
		SubscriptionStatus: claims.SubscriptionStatus,
		Email:              claims.Email,
		Role:               claims.Role,
		IssuedAt:           claims.RegisteredClaims.IssuedAt.Time,
		ExpiredAt:          claims.RegisteredClaims.ExpiresAt.Time,
	}

	validationErr := payload.Valid()
	if validationErr != nil {
		return nil, validationErr
	}

	return payload, nil
}
