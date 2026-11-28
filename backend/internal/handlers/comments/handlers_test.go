package comments_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coderianx/Lattice/backend/internal/handlers/comments"
	"github.com/coderianx/Lattice/backend/internal/middlewares"
	"github.com/coderianx/Lattice/backend/internal/models"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests hold the DB-free contract of the comment handlers:
// malformed JSON, invalid fields and malformed ids are rejected before
// any repository call, so no database is needed.

func withTestClaims(r *http.Request) *http.Request {
	return r.WithContext(middlewares.WithClaims(r.Context(), &models.Claims{
		UserID:   42,
		Username: "ada",
	}))
}

func newJSONRequest(t *testing.T, method, target string, body any) *http.Request {
	t.Helper()

	var payload []byte

	if raw, ok := body.(string); ok {
		payload = []byte(raw)
	} else {
		var err error

		payload, err = json.Marshal(body)
		require.NoError(t, err)
	}

	return httptest.NewRequest(method, target, bytes.NewReader(payload))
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

func TestCreateNewCommentHandler(t *testing.T) {
	t.Parallel()

	// A minimal mux so chi.URLParam actually extracts the {id} value.
	mux := chi.NewMux()
	mux.Post("/api/v1/posts/{id}/comments", comments.CreateNewCommentHandler)

	tests := []struct {
		name    string
		claims  bool
		target  string
		body    any
		want    int
		wantErr string
	}{
		{
			name:    "no token",
			claims:  false,
			target:  "/api/v1/posts/1/comments",
			body:    map[string]any{"content": "hello"},
			want:    401,
			wantErr: "unauthorized",
		},
		{
			name:    "non-numeric post id",
			claims:  true,
			target:  "/api/v1/posts/abc/comments",
			body:    map[string]any{"content": "hello"},
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "zero post id",
			claims:  true,
			target:  "/api/v1/posts/0/comments",
			body:    map[string]any{"content": "hello"},
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "negative post id",
			claims:  true,
			target:  "/api/v1/posts/-5/comments",
			body:    map[string]any{"content": "hello"},
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "id overflows int64",
			claims:  true,
			target:  "/api/v1/posts/99999999999999999999/comments",
			body:    map[string]any{"content": "hello"},
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "malformed JSON",
			claims:  true,
			target:  "/api/v1/posts/1/comments",
			body:    "{not-json",
			want:    400,
			wantErr: "invalid_request",
		},
		{
			name:    "non-numeric parent comment id in body",
			claims:  true,
			target:  "/api/v1/posts/1/comments",
			body:    map[string]any{"content": "hello", "parent_comment_id": "forty-two"},
			want:    400,
			wantErr: "invalid_request",
		},
		{
			name:    "missing content key",
			claims:  true,
			target:  "/api/v1/posts/1/comments",
			body:    map[string]any{"parent_comment_id": 5},
			want:    400,
			wantErr: "invalid_content",
		},
		{
			name:    "empty content",
			claims:  true,
			target:  "/api/v1/posts/1/comments",
			body:    map[string]any{"content": ""},
			want:    400,
			wantErr: "invalid_content",
		},
		{
			name:    "whitespace-only content is empty after normalization",
			claims:  true,
			target:  "/api/v1/posts/1/comments",
			body:    map[string]any{"content": "  "},
			want:    400,
			wantErr: "invalid_content",
		},
		{
			name:    "content above maximum length",
			claims:  true,
			target:  "/api/v1/posts/1/comments",
			body:    map[string]any{"content": strings.Repeat("x", 1001)},
			want:    400,
			wantErr: "invalid_content",
		},
		{
			name:    "zero parent comment id",
			claims:  true,
			target:  "/api/v1/posts/1/comments",
			body:    map[string]any{"content": "hello", "parent_comment_id": 0},
			want:    400,
			wantErr: "invalid_parent_comment_id",
		},
		{
			name:    "negative parent comment id",
			claims:  true,
			target:  "/api/v1/posts/1/comments",
			body:    map[string]any{"content": "hello", "parent_comment_id": -5},
			want:    400,
			wantErr: "invalid_parent_comment_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := newJSONRequest(t, http.MethodPost, tt.target, tt.body)

			if tt.claims {
				req = withTestClaims(req)
			}

			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			assertErrorResponse(t, rec, tt.want, tt.wantErr)
		})
	}
}

func TestListPostCommentsHandler(t *testing.T) {
	t.Parallel()

	// A minimal mux so the {id} segment and the query string reach the
	// handler as they would through the real router.
	mux := chi.NewMux()
	mux.Get("/api/v1/posts/{id}/comments", comments.ListPostCommentsHandler)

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
			target:  "/api/v1/posts/1/comments",
			want:    401,
			wantErr: "unauthorized",
		},
		{
			name:    "non-numeric id",
			claims:  true,
			target:  "/api/v1/posts/abc/comments",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "zero id",
			claims:  true,
			target:  "/api/v1/posts/0/comments",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "negative id",
			claims:  true,
			target:  "/api/v1/posts/-5/comments",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "id overflows int64",
			claims:  true,
			target:  "/api/v1/posts/99999999999999999999/comments",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "non-numeric limit",
			claims:  true,
			target:  "/api/v1/posts/1/comments?limit=abc",
			want:    400,
			wantErr: "invalid_limit",
		},
		{
			name:    "limit below minimum",
			claims:  true,
			target:  "/api/v1/posts/1/comments?limit=0",
			want:    400,
			wantErr: "invalid_limit",
		},
		{
			name:    "limit above maximum",
			claims:  true,
			target:  "/api/v1/posts/1/comments?limit=51",
			want:    400,
			wantErr: "invalid_limit",
		},
		{
			name:    "non-numeric offset",
			claims:  true,
			target:  "/api/v1/posts/1/comments?offset=abc",
			want:    400,
			wantErr: "invalid_offset",
		},
		{
			name:    "negative offset",
			claims:  true,
			target:  "/api/v1/posts/1/comments?offset=-1",
			want:    400,
			wantErr: "invalid_offset",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodGet, tt.target, nil)

			if tt.claims {
				req = withTestClaims(req)
			}

			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			assertErrorResponse(t, rec, tt.want, tt.wantErr)
		})
	}
}

func TestDeleteCommentHandler(t *testing.T) {
	t.Parallel()

	// A minimal mux so chi.URLParam actually extracts the {id} and
	// {comment_id} values.
	mux := chi.NewMux()
	mux.Delete("/api/v1/posts/{id}/comments/{comment_id}", comments.DeleteCommentHandler)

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
			target:  "/api/v1/posts/1/comments/2",
			want:    401,
			wantErr: "unauthorized",
		},
		{
			name:    "non-numeric post id",
			claims:  true,
			target:  "/api/v1/posts/abc/comments/2",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "zero post id",
			claims:  true,
			target:  "/api/v1/posts/0/comments/2",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "negative post id",
			claims:  true,
			target:  "/api/v1/posts/-5/comments/2",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "non-numeric comment id",
			claims:  true,
			target:  "/api/v1/posts/1/comments/abc",
			want:    400,
			wantErr: "invalid_comment_id",
		},
		{
			name:    "zero comment id",
			claims:  true,
			target:  "/api/v1/posts/1/comments/0",
			want:    400,
			wantErr: "invalid_comment_id",
		},
		{
			name:    "negative comment id",
			claims:  true,
			target:  "/api/v1/posts/1/comments/-5",
			want:    400,
			wantErr: "invalid_comment_id",
		},
		{
			name:    "comment id overflows int64",
			claims:  true,
			target:  "/api/v1/posts/1/comments/99999999999999999999",
			want:    400,
			wantErr: "invalid_comment_id",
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
