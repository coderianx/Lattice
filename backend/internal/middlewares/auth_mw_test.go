package middlewares_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coderianx/Lattice/backend/internal/middlewares"
	"github.com/coderianx/Lattice/backend/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testSecret = "mw-test-secret"

func signToken(t *testing.T, secret string, method jwt.SigningMethod, claims models.Claims) string {
	t.Helper()

	token := jwt.NewWithClaims(method, claims)

	signed, err := token.SignedString([]byte(secret))
	require.NoError(t, err)

	return signed
}

func validClaims() models.Claims {
	return models.Claims{
		UserID:   42,
		Username: "ada",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "lattice",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * time.Minute)),
		},
	}
}

func TestAuth(t *testing.T) {
	// t.Setenv keeps this test sequential: it mutates process environment.
	t.Setenv("JWT_SECRET", testSecret)

	tests := []struct {
		name        string
		authHeader  string
		wantStatus  int
		wantErrCode string // empty when the request should reach next
		wantNext    bool
	}{
		{
			name:       "valid token reaches next handler",
			authHeader: "Bearer " + signToken(t, testSecret, jwt.SigningMethodHS256, validClaims()),
			wantNext:   true,
		},
		{
			name:        "missing Authorization header",
			authHeader:  "",
			wantStatus:  401,
			wantErrCode: "invalid_token",
		},
		{
			name:        "header without Bearer scheme",
			authHeader:  "Token " + signToken(t, testSecret, jwt.SigningMethodHS256, validClaims()),
			wantStatus:  401,
			wantErrCode: "invalid_token",
		},
		{
			name:        "Bearer with garbage token",
			authHeader:  "Bearer not-a-jwt",
			wantStatus:  401,
			wantErrCode: "invalid_token",
		},
		{
			name:        "Bearer with an empty token",
			authHeader:  "Bearer ",
			wantStatus:  401,
			wantErrCode: "invalid_token",
		},
		{
			name:        "token signed with attacker secret",
			authHeader:  "Bearer " + signToken(t, "attacker-secret", jwt.SigningMethodHS256, validClaims()),
			wantStatus:  401,
			wantErrCode: "invalid_token",
		},
		{
			name:        "token signed with a disallowed algorithm",
			authHeader:  "Bearer " + signToken(t, testSecret, jwt.SigningMethodHS384, validClaims()),
			wantStatus:  401,
			wantErrCode: "invalid_token",
		},
		{
			name: "expired token reports token_expired",
			authHeader: "Bearer " + signToken(t, testSecret, jwt.SigningMethodHS256, models.Claims{
				UserID:   42,
				Username: "ada",
				RegisteredClaims: jwt.RegisteredClaims{
					Issuer:    "lattice",
					IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
				},
			}),
			wantStatus:  401,
			wantErrCode: "token_expired",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nextCalled := false

			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true

				claims, ok := middlewares.ClaimsFromContext(r.Context())
				require.True(t, ok, "next handler must find claims in context")
				require.NotNil(t, claims)
				assert.Equal(t, int64(42), claims.UserID)
				assert.Equal(t, "ada", claims.Username)

				w.WriteHeader(200)
			})

			req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)

			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			rec := httptest.NewRecorder()

			middlewares.Auth(next).ServeHTTP(rec, req)

			if tt.wantNext {
				assert.Equal(t, 200, rec.Code)
				assert.True(t, nextCalled)

				return
			}

			assert.False(t, nextCalled)
			assert.Equal(t, tt.wantStatus, rec.Code)

			var body map[string]any

			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, tt.wantErrCode, body["error"])
		})
	}
}

func TestAuth_MissingSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "")

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("next must not run without a configured secret")
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	req.Header.Set("Authorization", "Bearer whatever")

	rec := httptest.NewRecorder()

	middlewares.Auth(next).ServeHTTP(rec, req)

	assert.Equal(t, 500, rec.Code)

	var body map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "internal_error", body["error"])
}

func TestClaimsFromContext(t *testing.T) {
	t.Parallel()

	claims, ok := middlewares.ClaimsFromContext(context.Background())

	assert.False(t, ok)
	assert.Nil(t, claims)
}

func TestWithClaims(t *testing.T) {
	t.Parallel()

	want := &models.Claims{UserID: 42, Username: "ada"}

	ctx := middlewares.WithClaims(context.Background(), want)

	got, ok := middlewares.ClaimsFromContext(ctx)

	assert.True(t, ok)
	assert.Same(t, want, got)

	// The original context must stay untouched.
	_, ok = middlewares.ClaimsFromContext(context.Background())

	assert.False(t, ok)
}
