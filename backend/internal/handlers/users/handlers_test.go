package users

import (
	"bytes"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coderianx/Lattice/backend/internal/middlewares"
	"github.com/coderianx/Lattice/backend/internal/models"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests hold the DB-free contract of the user handlers: token,
// form and content-type failures are rejected before any repository or
// ImageKit call, so no database and no network are needed.

func withTestClaims(r *http.Request) *http.Request {
	return r.WithContext(middlewares.WithClaims(r.Context(), &models.Claims{
		UserID:   42,
		Username: "ada",
	}))
}

func pngFixture() []byte {
	return []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x00}
}

func multipartBody(t *testing.T, content []byte) (*bytes.Buffer, string) {
	t.Helper()

	var buf bytes.Buffer

	writer := multipart.NewWriter(&buf)

	part, err := writer.CreateFormFile(avatarFileField, "avatar.png")

	require.NoError(t, err)

	_, err = part.Write(content)

	require.NoError(t, err)

	require.NoError(t, writer.Close())

	return &buf, writer.FormDataContentType()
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

func TestUploadProfileHandler(t *testing.T) {
	newUpload := func(t *testing.T, content []byte) *http.Request {
		t.Helper()

		buf, contentType := multipartBody(t, content)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/users/me/avatar", buf)
		req.Header.Set("Content-Type", contentType)

		return withTestClaims(req)
	}

	t.Run("no token", func(t *testing.T) {
		t.Parallel()

		buf, contentType := multipartBody(t, pngFixture())

		req := httptest.NewRequest(http.MethodPost, "/api/v1/users/me/avatar", buf)
		req.Header.Set("Content-Type", contentType)

		rec := httptest.NewRecorder()

		UploadProfileHandler(rec, req)

		assertErrorResponse(t, rec, 401, "invalid_token")
	})

	t.Run("non-multipart body is rejected", func(t *testing.T) {
		t.Parallel()

		req := withTestClaims(
			httptest.NewRequest(
				http.MethodPost,
				"/api/v1/users/me/avatar",
				bytes.NewReader([]byte("{not a form}")),
			),
		)

		rec := httptest.NewRecorder()

		UploadProfileHandler(rec, req)

		assertErrorResponse(t, rec, 400, "invalid_file")
	})

	t.Run("multipart body without the avatar field", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer

		writer := multipart.NewWriter(&buf)

		require.NoError(t, writer.WriteField("other", "value"))
		require.NoError(t, writer.Close())

		req := httptest.NewRequest(http.MethodPost, "/api/v1/users/me/avatar", &buf)
		req.Header.Set("Content-Type", writer.FormDataContentType())

		rec := httptest.NewRecorder()

		UploadProfileHandler(rec, withTestClaims(req))

		assertErrorResponse(t, rec, 400, "invalid_file")
	})

	t.Run("text file is not an image", func(t *testing.T) {
		t.Parallel()

		req := newUpload(t, []byte("definitely not an image"))

		rec := httptest.NewRecorder()

		UploadProfileHandler(rec, req)

		assertErrorResponse(t, rec, 400, "unsupported_media_type")
	})

	t.Run("body above the limit reports file_too_large", func(t *testing.T) {
		t.Parallel()

		big := append(pngFixture(), make([]byte, maxAvatarBytes)...)

		req := newUpload(t, big)

		rec := httptest.NewRecorder()

		UploadProfileHandler(rec, req)

		assertErrorResponse(t, rec, 400, "file_too_large")
	})

	t.Run("missing ImageKit key fails closed with 500", func(t *testing.T) {
		// t.Setenv keeps this subtest sequential: it mutates the process
		// environment.
		t.Setenv("IMAGE_KIT_SECRET_KEY", "")

		req := newUpload(t, pngFixture())

		rec := httptest.NewRecorder()

		UploadProfileHandler(rec, req)

		assertErrorResponse(t, rec, 500, "internal_error")
	})
}

func TestGetMeHandler(t *testing.T) {
	t.Parallel()

	t.Run("no token", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()

		GetMeHandler(rec, httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil))

		assertErrorResponse(t, rec, 401, "invalid_token")
	})
}

func TestGetUserHandler(t *testing.T) {
	t.Parallel()

	// A minimal mux so chi.URLParam actually extracts the {username} value.
	mux := chi.NewMux()
	mux.Get("/api/v1/users/{username}", GetUserHandler)

	t.Run("no token", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/users/ada", nil))

		assertErrorResponse(t, rec, 401, "invalid_token")
	})

	t.Run("username that cannot be valid", func(t *testing.T) {
		t.Parallel()

		req := withTestClaims(httptest.NewRequest(http.MethodGet, "/api/v1/users/ab", nil))

		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		assertErrorResponse(t, rec, 400, "invalid_username")
	})

	t.Run("username above maximum length", func(t *testing.T) {
		t.Parallel()

		req := withTestClaims(
			httptest.NewRequest(http.MethodGet, "/api/v1/users/"+strings.Repeat("a", 33), nil),
		)

		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		assertErrorResponse(t, rec, 400, "invalid_username")
	})
}

func TestWriteUploadError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		err         error
		wantErrCode string
	}{
		{
			name:        "body over the limit reports file_too_large",
			err:         &http.MaxBytesError{Limit: maxAvatarBytes},
			wantErrCode: "file_too_large",
		},
		{
			name:        "any other form error reports invalid_file",
			err:         errors.New("http: no such file"),
			wantErrCode: "invalid_file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()

			writeUploadError(rec, tt.err)

			assertErrorResponse(t, rec, 400, tt.wantErrCode)
		})
	}
}

func TestIsAllowedImage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		data  []byte
		allow bool
	}{
		{
			name:  "jpeg signature",
			data:  append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, make([]byte, 16)...),
			allow: true,
		},
		{
			name:  "png signature",
			data:  append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, make([]byte, 16)...),
			allow: true,
		},
		{
			name:  "webp signature",
			data:  append([]byte("RIFF\x00\x00\x00\x00WEBP"), make([]byte, 16)...),
			allow: true,
		},
		{
			name:  "gif is not accepted",
			data:  append([]byte("GIF89a"), make([]byte, 16)...),
			allow: false,
		},
		{
			name:  "plain text is not an image",
			data:  []byte("definitely not an image"),
			allow: false,
		},
		{
			name:  "empty data is not an image",
			data:  []byte{},
			allow: false,
		},
		{
			name:  "binary garbage is not an image",
			data:  []byte{0x00, 0x01, 0x02, 0x03},
			allow: false,
		},
		{
			name:  "image header in a large payload is sniffed from the first bytes",
			data:  append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, make([]byte, 1024)...),
			allow: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.allow, isAllowedImage(tt.data))
		})
	}
}

func TestIsWebp(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data []byte
		want bool
	}{
		{
			name: "full 12-byte signature",
			data: []byte("RIFF\x00\x00\x00\x00WEBP"),
			want: true,
		},
		{
			name: "signature with trailing container bytes",
			data: append([]byte("RIFF\x00\x00\x00\x00WEBP"), make([]byte, 8)...),
			want: true,
		},
		{
			name: "truncated below 12 bytes",
			data: []byte("RIFF\x00\x00\x00"),
			want: false,
		},
		{
			name: "RIFF container holding something else",
			data: []byte("RIFF\x00\x00\x00\x00WAVE"),
			want: false,
		},
		{
			name: "not a RIFF container",
			data: []byte("JUNKJUNKJUNKJUNK"),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, isWebp(tt.data))
		})
	}
}
