package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coderianx/Lattice/backend/internal/handlers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAPIRouter_SPA pins the priority between the embedded SPA wildcard
// and the API subtree: registered API routes always win, while unknown
// client-side paths fall through to the SPA handler.
func TestAPIRouter_SPA(t *testing.T) {
	t.Parallel()

	newRouter := func(t *testing.T) (http.Handler, *int) {
		t.Helper()

		calls := 0
		spa := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls++

			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("spa-shell"))
		})

		return handlers.APIRouter(spa), &calls
	}

	t.Run("root serves the SPA", func(t *testing.T) {
		t.Parallel()

		router, calls := newRouter(t)

		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

		assert.Equal(t, 200, rec.Code)
		assert.Equal(t, "spa-shell", rec.Body.String())
		assert.Equal(t, 1, *calls)
	})

	t.Run("client-side routes serve the SPA", func(t *testing.T) {
		t.Parallel()

		router, calls := newRouter(t)

		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/dashboard/posts/42", nil))

		assert.Equal(t, 200, rec.Code)
		assert.Equal(t, "spa-shell", rec.Body.String())
		assert.Equal(t, 1, *calls)
	})

	t.Run("API routes win over the SPA", func(t *testing.T) {
		t.Parallel()

		router, calls := newRouter(t)

		rec := httptest.NewRecorder()

		router.ServeHTTP(
			rec,
			httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader("{not-json")),
		)

		assert.Equal(t, 400, rec.Code)
		assert.Equal(t, 0, *calls)

		var body map[string]any

		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "invalid_request", body["error"])
	})

	t.Run("wrong method on an API route is not answered by the SPA", func(t *testing.T) {
		t.Parallel()

		router, calls := newRouter(t)

		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/auth/register", nil))

		assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
		assert.Equal(t, 0, *calls)
	})
}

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

			handlers.APIRouter(nil).ServeHTTP(rec, req)

			assert.Equal(t, 401, rec.Code)

			var body map[string]any

			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, tt.wantErrCode, body["error"])
		})
	}
}
