package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/http/httputils"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/http/token"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
	"github.com/rs/zerolog/log"
)

const (
	bearerAuth = "bearer"
)

func Authentication(tokenMaker *token.JWTMaker) func(next http.Handler) http.Handler {
	if tokenMaker == nil {
		fmt.Println("JWTMaker is not initialized")
	}

	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")

			requestID := GetRequestID(r.Context())

			if len(auth) == 0 {
				log.Info().Str("id", requestID).Str("error message", "empty authorization header").Msg("request error")
				_ = httputils.Encode(w, r, http.StatusUnauthorized, domainerr.HTTPErrorBody{
					Code:   domainerr.UnauthorizedError,
					Errors: "Empty Authorization Header",
				})
				return
			}

			fields := strings.Fields(auth)

			if len(fields) < 2 {
				log.Info().Str("id", requestID).Str("error message", "invalid authorization header").Msg("request error")
				_ = httputils.Encode(w, r, http.StatusUnauthorized, domainerr.HTTPErrorBody{
					Code:   domainerr.UnauthorizedError,
					Errors: "Invalid Authorization Header",
				})
				return
			}

			authorizationType := strings.ToLower(fields[0])
			if authorizationType != bearerAuth {
				log.Info().Str("id", requestID).Str("error message", "invalid authorization type").Msg("request error")
				_ = httputils.Encode(w, r, http.StatusUnauthorized, domainerr.HTTPErrorBody{
					Code:   domainerr.UnauthorizedError,
					Errors: "Invalid Authorization Type",
				})
				return
			}

			accessToken := fields[1]
			payload, err := tokenMaker.VerifyToken(accessToken)
			if err != nil {
				log.Info().Str("id", requestID).Str("error message", err.Error()).Msg("request error")
				_ = httputils.Encode(w, r, http.StatusUnauthorized, err.HTTPErrorBody)
				return
			}

			if payload.MerchantID.String() == "00000000-0000-0000-0000-000000000000" || payload.MerchantSlug == "" {
				invalidClaimErr := domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid merchant claims", errors.New("invalid merchant claims"))
				log.Info().Str("id", requestID).Str("error message", invalidClaimErr.Error()).Msg("request error")
				_ = httputils.Encode(w, r, http.StatusUnauthorized, invalidClaimErr.HTTPErrorBody)
				return
			}

			ctx := r.Context()
			ctx = context.WithValue(ctx, KeyAuthUser, payload)

			next.ServeHTTP(w, r.WithContext(ctx))
		}

		return http.HandlerFunc(fn)
	}
}
