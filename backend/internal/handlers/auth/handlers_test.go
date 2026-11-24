package auth_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/coderianx/Lattice/backend/internal/handlers/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests hold the DB-free contract of the auth handlers: malformed
// JSON and invalid fields are rejected before any repository call, so
// the exact response is assertable without a database.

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

func TestRegisterHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		body    any
		want    int
		wantErr string
	}{
		{
			name:    "malformed JSON",
			body:    "{not-json",
			want:    400,
			wantErr: "invalid_request",
		},
		{
			name: "empty name",
			body: map[string]any{
				"name":     "",
				"username": "ada",
				"password": "correct horse",
			},
			want:    400,
			wantErr: "invalid_name",
		},
		{
			name: "username below minimum length",
			body: map[string]any{
				"name":     "Ada Lovelace",
				"username": "ab",
				"password": "correct horse",
			},
			want:    400,
			wantErr: "invalid_username",
		},
		{
			name: "password below minimum length",
			body: map[string]any{
				"name":     "Ada Lovelace",
				"username": "ada",
				"password": "short",
			},
			want:    400,
			wantErr: "invalid_password",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()

			auth.RegisterHandler(
				rec,
				newJSONRequest(t, http.MethodPost, "/api/v1/auth/register", tt.body),
			)

			assertErrorResponse(t, rec, tt.want, tt.wantErr)
		})
	}
}

func TestLoginHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		body    any
		want    int
		wantErr string
	}{
		{
			name:    "malformed JSON",
			body:    "{not-json",
			want:    400,
			wantErr: "invalid_request",
		},
		{
			name: "username below minimum length",
			body: map[string]any{
				"username": "ab",
				"password": "correct horse",
			},
			want:    400,
			wantErr: "invalid_username",
		},
		{
			name: "password below minimum length",
			body: map[string]any{
				"username": "ada",
				"password": "short",
			},
			want:    400,
			wantErr: "invalid_password",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()

			auth.LoginHandler(
				rec,
				newJSONRequest(t, http.MethodPost, "/api/v1/auth/login", tt.body),
			)

			assertErrorResponse(t, rec, tt.want, tt.wantErr)
		})
	}
}

func TestRefreshHandler(t *testing.T) {
	t.Parallel()

	t.Run("malformed JSON", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()

		auth.RefreshHandler(
			rec,
			newJSONRequest(t, http.MethodPost, "/api/v1/auth/refresh", "{not-json"),
		)

		assertErrorResponse(t, rec, 400, "invalid_request")
	})
}
