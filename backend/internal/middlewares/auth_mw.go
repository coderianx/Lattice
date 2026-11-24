// Package middlewares provides HTTP middlewares shared across the Lattice
// API; currently Bearer-token authentication.
package middlewares

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"

	"github.com/coderianx/Lattice/backend/internal/models"
	"github.com/golang-jwt/jwt/v5"
)

const bearerPrefix = "Bearer "

type claimsContextKey int

const claimsKey claimsContextKey = iota

// Auth guards downstream handlers behind a valid Bearer access token.
// On success the token claims become available to the request context
// via ClaimsFromContext.
func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		secret := os.Getenv("JWT_SECRET")

		if len(secret) == 0 {
			writeAuthError(w, 500, "internal_error")

			return
		}

		header := r.Header.Get("Authorization")

		if !strings.HasPrefix(header, bearerPrefix) {
			writeAuthError(w, 401, "invalid_token")

			return
		}

		token := strings.TrimPrefix(header, bearerPrefix)

		parsed, err := jwt.ParseWithClaims(
			token,
			&models.Claims{},
			func(*jwt.Token) (any, error) { return []byte(secret), nil },
			jwt.WithValidMethods([]string{"HS256"}),
		)

		if err != nil || !parsed.Valid {
			if errors.Is(err, jwt.ErrTokenExpired) {
				writeAuthError(w, 401, "token_expired")

				return
			}

			writeAuthError(w, 401, "invalid_token")

			return
		}

		claims, ok := parsed.Claims.(*models.Claims)

		if !ok {
			writeAuthError(w, 401, "invalid_token")

			return
		}

		ctx := context.WithValue(r.Context(), claimsKey, claims)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ClaimsFromContext returns the claims stored by the Auth middleware.
func ClaimsFromContext(ctx context.Context) (*models.Claims, bool) {
	claims, ok := ctx.Value(claimsKey).(*models.Claims)

	return claims, ok
}

// WithClaims returns a copy of ctx carrying claims, exactly as the Auth
// middleware does after verifying a token. Production code does not need
// it; it exists so tests can exercise protected handlers directly.
func WithClaims(ctx context.Context, claims *models.Claims) context.Context {
	return context.WithValue(ctx, claimsKey, claims)
}

func writeAuthError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(status)

	json.NewEncoder(w).Encode(map[string]any{
		"error": code,
	})
}
