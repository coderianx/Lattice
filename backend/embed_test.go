package main

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coderianx/Lattice/backend/internal/handlers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func serveUI(t *testing.T, method, target string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	uiHandler().ServeHTTP(rec, httptest.NewRequest(method, target, nil))

	return rec
}

func TestUIHandler(t *testing.T) {
	t.Parallel()

	t.Run("serves index.html at the root", func(t *testing.T) {
		t.Parallel()

		rec := serveUI(t, http.MethodGet, "/")

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Header().Get("Content-Type"), "text/html")
		assert.Contains(t, rec.Body.String(), `id="root"`)
	})

	t.Run("serves index.html for client-side routes", func(t *testing.T) {
		t.Parallel()

		rec := serveUI(t, http.MethodGet, "/dashboard/posts/42")

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Header().Get("Content-Type"), "text/html")
		assert.Contains(t, rec.Body.String(), `id="root"`)
	})

	t.Run("serves index.html for unknown files", func(t *testing.T) {
		t.Parallel()

		rec := serveUI(t, http.MethodGet, "/assets/does-not-exist.js")

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `id="root"`)
	})

	t.Run("serves built assets directly", func(t *testing.T) {
		t.Parallel()

		styles, err := fs.Glob(distFS, "ui/dist/assets/*.css")
		require.NoError(t, err)
		require.NotEmpty(t, styles, "the embedded build must contain a stylesheet")

		path := "/" + strings.TrimPrefix(styles[0], "ui/dist/")

		rec := serveUI(t, http.MethodGet, path)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Header().Get("Content-Type"), "text/css")
		assert.NotEmpty(t, rec.Body.String())
	})

	t.Run("responds to HEAD without a body", func(t *testing.T) {
		t.Parallel()

		rec := serveUI(t, http.MethodHead, "/")

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Empty(t, rec.Body.String())
	})

	t.Run("rejects API paths", func(t *testing.T) {
		t.Parallel()

		rec := serveUI(t, http.MethodGet, "/api/v1/posts")

		assert.Equal(t, http.StatusNotFound, rec.Code)
		assert.NotContains(t, rec.Body.String(), `id="root"`)
	})

	t.Run("rejects non-GET methods", func(t *testing.T) {
		t.Parallel()

		rec := serveUI(t, http.MethodPost, "/")

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

// TestComposedRouter proves the two halves fit together: API misses stay
// JSON 404s even though the SPA wildcard is mounted, while client-side
// routes still receive index.html.
func TestComposedRouter(t *testing.T) {
	t.Parallel()

	router := handlers.APIRouter(uiHandler())

	t.Run("API misses never receive the SPA shell", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/does-not-exist", nil))

		assert.Equal(t, http.StatusNotFound, rec.Code)
		assert.NotContains(t, rec.Body.String(), `id="root"`)
	})

	t.Run("client-side routes receive the SPA shell", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/dashboard/posts/42", nil))

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `id="root"`)
	})
}
