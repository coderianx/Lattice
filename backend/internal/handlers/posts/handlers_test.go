package posts_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coderianx/Lattice/backend/internal/handlers/posts"
	"github.com/coderianx/Lattice/backend/internal/middlewares"
	"github.com/coderianx/Lattice/backend/internal/models"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests hold the DB-free contract of the post handlers: malformed
// JSON, invalid fields and malformed ids are rejected before any
// repository call, so no database is needed.

func withTestClaims(r *http.Request) *http.Request {
	return r.WithContext(middlewares.WithClaims(r.Context(), &models.Claims{
		UserID:   42,
		Username: "ada",
	}))
}

func newJSONRequest(t *testing.T, target string, body any) *http.Request {
	t.Helper()

	var payload []byte

	if raw, ok := body.(string); ok {
		payload = []byte(raw)
	} else {
		var err error

		payload, err = json.Marshal(body)
		require.NoError(t, err)
	}

	return httptest.NewRequest(http.MethodPost, target, bytes.NewReader(payload))
}

func assertErrorResponse(
	t *testing.T,
	rec *httptest.ResponseRecorder,
	wantStatus int,
	wantCode string,
) {
	t.Helper()

	assert.Equal(t, wantStatus, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var body map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, map[string]any{"error": wantCode}, body)
}

func TestCreateNewPostHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		claims  bool
		body    any
		want    int
		wantErr string
	}{
		{
			name:    "no token",
			claims:  false,
			body:    "{not-json",
			want:    401,
			wantErr: "unauthorized",
		},
		{
			name:    "malformed JSON",
			claims:  true,
			body:    "{not-json",
			want:    400,
			wantErr: "invalid_request",
		},
		{
			name:    "empty content",
			claims:  true,
			body:    map[string]any{"content": ""},
			want:    400,
			wantErr: "invalid_content",
		},
		{
			name:    "content above maximum length",
			claims:  true,
			body:    map[string]any{"content": strings.Repeat("x", 1001)},
			want:    400,
			wantErr: "invalid_content",
		},
		{
			name:   "too many tags",
			claims: true,
			body: map[string]any{
				"content": "hello",
				"tags":    strings.Split("a b c d e f g h i j k", " "),
			},
			want:    400,
			wantErr: "invalid_tag",
		},
		{
			name:   "whitespace-only tag is empty after normalization",
			claims: true,
			body: map[string]any{
				"content": "hello",
				"tags":    []string{"  "},
			},
			want:    400,
			wantErr: "invalid_tag",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := newJSONRequest(t, "/api/v1/posts", tt.body)

			if tt.claims {
				req = withTestClaims(req)
			}

			rec := httptest.NewRecorder()

			posts.CreateNewPostHandler(rec, req)

			assertErrorResponse(t, rec, tt.want, tt.wantErr)
		})
	}
}

func TestDeletePostHandler(t *testing.T) {
	t.Parallel()

	// A minimal mux so chi.URLParam actually extracts the {id} value.
	mux := chi.NewMux()
	mux.Delete("/api/v1/posts/{id}", posts.DeletePostHandler)

	tests := []struct {
		name    string
		claims  bool
		target  string
		want    int
		wantErr string
	}{
		{
			name:    "no token",
			claims:  false,
			target:  "/api/v1/posts/1",
			want:    401,
			wantErr: "unauthorized",
		},
		{
			name:    "non-numeric id",
			claims:  true,
			target:  "/api/v1/posts/abc",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "zero id",
			claims:  true,
			target:  "/api/v1/posts/0",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "negative id",
			claims:  true,
			target:  "/api/v1/posts/-5",
			want:    400,
			wantErr: "invalid_post_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodDelete, tt.target, nil)

			if tt.claims {
				req = withTestClaims(req)
			}

			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			assertErrorResponse(t, rec, tt.want, tt.wantErr)
		})
	}
}
