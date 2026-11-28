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
		{
			name:    "id overflows int64",
			claims:  true,
			target:  "/api/v1/posts/99999999999999999999",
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

func TestListMyPostsHandler(t *testing.T) {
	t.Parallel()

	// A minimal mux so the query string reaches the handler as it would
	// through the real router.
	mux := chi.NewMux()
	mux.Get("/api/v1/posts", posts.ListMyPostsHandler)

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
			target:  "/api/v1/posts",
			want:    401,
			wantErr: "unauthorized",
		},
		{
			name:    "non-numeric limit",
			claims:  true,
			target:  "/api/v1/posts?limit=abc",
			want:    400,
			wantErr: "invalid_limit",
		},
		{
			name:    "limit below minimum",
			claims:  true,
			target:  "/api/v1/posts?limit=0",
			want:    400,
			wantErr: "invalid_limit",
		},
		{
			name:    "limit above maximum",
			claims:  true,
			target:  "/api/v1/posts?limit=51",
			want:    400,
			wantErr: "invalid_limit",
		},
		{
			name:    "non-numeric offset",
			claims:  true,
			target:  "/api/v1/posts?offset=abc",
			want:    400,
			wantErr: "invalid_offset",
		},
		{
			name:    "negative offset",
			claims:  true,
			target:  "/api/v1/posts?offset=-1",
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

func TestListPostsByUsernameHandler(t *testing.T) {
	t.Parallel()

	// A minimal mux so the {username} segment and the query string reach
	// the handler as they would through the real router.
	mux := chi.NewMux()
	mux.Get("/api/v1/posts/user/{username}", posts.ListPostsByUsernameHandler)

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
			target:  "/api/v1/posts/user/ada",
			want:    401,
			wantErr: "unauthorized",
		},
		{
			name:    "username below minimum length",
			claims:  true,
			target:  "/api/v1/posts/user/ab",
			want:    400,
			wantErr: "invalid_username",
		},
		{
			name:    "username above maximum length",
			claims:  true,
			target:  "/api/v1/posts/user/" + strings.Repeat("a", 33),
			want:    400,
			wantErr: "invalid_username",
		},
		{
			name:    "limit above maximum",
			claims:  true,
			target:  "/api/v1/posts/user/ada?limit=51",
			want:    400,
			wantErr: "invalid_limit",
		},
		{
			name:    "non-numeric limit",
			claims:  true,
			target:  "/api/v1/posts/user/ada?limit=abc",
			want:    400,
			wantErr: "invalid_limit",
		},
		{
			name:    "negative offset",
			claims:  true,
			target:  "/api/v1/posts/user/ada?offset=-1",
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

func TestLatestPostsHandler(t *testing.T) {
	t.Parallel()

	mux := chi.NewMux()
	mux.Get("/api/v1/posts/latest", posts.LatestPostsHandler)

	// The success path always touches the database, so only the token
	// branch is testable here.
	t.Run("no token", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()

		mux.ServeHTTP(
			rec,
			httptest.NewRequest(http.MethodGet, "/api/v1/posts/latest", nil),
		)

		assertErrorResponse(t, rec, 401, "unauthorized")
	})
}

func TestGetPostByIdHandler(t *testing.T) {
	t.Parallel()

	mux := chi.NewMux()
	mux.Get("/api/v1/posts/{id}", posts.GetPostByIdHandler)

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
		{
			name:    "id overflows int64",
			claims:  true,
			target:  "/api/v1/posts/99999999999999999999",
			want:    400,
			wantErr: "invalid_post_id",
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

func TestLikePostHandler(t *testing.T) {
	t.Parallel()

	// A minimal mux so chi.URLParam actually extracts the {id} value.
	mux := chi.NewMux()
	mux.Post("/api/v1/posts/{id}/like", posts.LikePostHandler)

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
			target:  "/api/v1/posts/1/like",
			want:    401,
			wantErr: "unauthorized",
		},
		{
			name:    "non-numeric id",
			claims:  true,
			target:  "/api/v1/posts/abc/like",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "zero id",
			claims:  true,
			target:  "/api/v1/posts/0/like",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "negative id",
			claims:  true,
			target:  "/api/v1/posts/-5/like",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "id overflows int64",
			claims:  true,
			target:  "/api/v1/posts/99999999999999999999/like",
			want:    400,
			wantErr: "invalid_post_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodPost, tt.target, nil)

			if tt.claims {
				req = withTestClaims(req)
			}

			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			assertErrorResponse(t, rec, tt.want, tt.wantErr)
		})
	}
}

func TestUnlikePostHandler(t *testing.T) {
	t.Parallel()

	// A minimal mux so chi.URLParam actually extracts the {id} value.
	mux := chi.NewMux()
	mux.Delete("/api/v1/posts/{id}/like", posts.UnlikePostHandler)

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
			target:  "/api/v1/posts/1/like",
			want:    401,
			wantErr: "unauthorized",
		},
		{
			name:    "non-numeric id",
			claims:  true,
			target:  "/api/v1/posts/abc/like",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "zero id",
			claims:  true,
			target:  "/api/v1/posts/0/like",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "negative id",
			claims:  true,
			target:  "/api/v1/posts/-5/like",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "id overflows int64",
			claims:  true,
			target:  "/api/v1/posts/99999999999999999999/like",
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

func TestStatusPostLikeHandler(t *testing.T) {
	t.Parallel()

	// A minimal mux so chi.URLParam actually extracts the {id} value.
	mux := chi.NewMux()
	mux.Get("/api/v1/posts/{id}/like", posts.StatusPostLikeHandler)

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
			target:  "/api/v1/posts/1/like",
			want:    401,
			wantErr: "unauthorized",
		},
		{
			name:    "non-numeric id",
			claims:  true,
			target:  "/api/v1/posts/abc/like",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "zero id",
			claims:  true,
			target:  "/api/v1/posts/0/like",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "negative id",
			claims:  true,
			target:  "/api/v1/posts/-5/like",
			want:    400,
			wantErr: "invalid_post_id",
		},
		{
			name:    "id overflows int64",
			claims:  true,
			target:  "/api/v1/posts/99999999999999999999/like",
			want:    400,
			wantErr: "invalid_post_id",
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
