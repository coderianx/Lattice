package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/coderianx/Lattice/backend/internal/handlers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The unauthorized path through the real router needs no database: the
// Auth middleware rejects requests before any handler touches store.DB.
func TestProtectedRoutes_Unauthorized(t *testing.T) {
	// t.Setenv keeps this test sequential: it mutates process environment.
	t.Setenv("JWT_SECRET", "router-test-secret")

	tests := []struct {
		name        string
		method      string
		target      string
		authHeader  string
		wantErrCode string
	}{
		{
			name:        "missing Authorization header on users/me",
			method:      http.MethodGet,
			target:      "/api/v1/users/me",
			authHeader:  "",
			wantErrCode: "invalid_token",
		},
		{
			name:        "non-Bearer scheme on users/me",
			method:      http.MethodGet,
			target:      "/api/v1/users/me",
			authHeader:  "Token abc.def.ghi",
			wantErrCode: "invalid_token",
		},
		{
			name:        "missing Authorization header on post creation",
			method:      http.MethodPost,
			target:      "/api/v1/posts",
			authHeader:  "",
			wantErrCode: "invalid_token",
		},
		{
			name:        "garbage token on post creation",
			method:      http.MethodPost,
			target:      "/api/v1/posts",
			authHeader:  "Bearer not-a-jwt",
			wantErrCode: "invalid_token",
		},
		{
			name:        "missing Authorization header on post deletion",
			method:      http.MethodDelete,
			target:      "/api/v1/posts/1",
			authHeader:  "",
			wantErrCode: "invalid_token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.target, nil)

			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			rec := httptest.NewRecorder()

			handlers.APIRouter().ServeHTTP(rec, req)

			assert.Equal(t, 401, rec.Code)

			var body map[string]any

			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, tt.wantErrCode, body["error"])
		})
	}
}
