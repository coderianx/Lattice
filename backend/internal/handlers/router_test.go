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
func TestUsersMe_Unauthorized(t *testing.T) {
	// t.Setenv keeps this test sequential: it mutates process environment.
	t.Setenv("JWT_SECRET", "router-test-secret")

	tests := []struct {
		name        string
		authHeader  string
		wantErrCode string
	}{
		{"missing Authorization header", "", "invalid_token"},
		{"non-Bearer scheme", "Token abc.def.ghi", "invalid_token"},
		{"garbage token", "Bearer not-a-jwt", "invalid_token"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)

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
