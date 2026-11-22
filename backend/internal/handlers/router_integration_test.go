//go:build integration

package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/coderianx/Lattice/backend/internal/handlers"
	"github.com/coderianx/Lattice/backend/internal/repository"
	"github.com/coderianx/Lattice/backend/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func requireDatabase(t *testing.T) {
	t.Helper()

	if os.Getenv("DB_URL") == "" {
		t.Skip("DB_URL not set: skipping integration test")
	}

	require.NoError(t, store.ConnectDatabase())
	require.NoError(t, store.CreateTables())
}

func doJSON(
	t *testing.T,
	method, target, token string,
	body any,
) *httptest.ResponseRecorder {
	t.Helper()

	var payload []byte

	if body != nil {
		if raw, ok := body.(string); ok {
			payload = []byte(raw)
		} else {
			var err error

			payload, err = json.Marshal(body)
			require.NoError(t, err)
		}
	}

	req := httptest.NewRequest(method, target, bytes.NewReader(payload))

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()

	handlers.APIRouter().ServeHTTP(rec, req)

	return rec
}

// TestUsersMeFlow walks the real router: register, login, read the
// authenticated profile, then prove that a deleted account answers 404
// even while its access token is still technically valid.
func TestUsersMeFlow(t *testing.T) {
	requireDatabase(t)

	username := fmt.Sprintf("it_%d", time.Now().UnixNano())
	password := "correct horse battery staple"

	t.Cleanup(func() {
		_, _ = store.DB.Exec(
			context.Background(),
			"DELETE FROM users WHERE username = $1",
			username,
		)
	})

	rec := doJSON(t, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"name":     "Integration User",
		"username": username,
		"password": password,
	})
	require.Equal(t, 201, rec.Code)

	rec = doJSON(t, http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": username,
		"password": password,
	})
	require.Equal(t, 200, rec.Code)

	var loginBody map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &loginBody))

	accessToken, ok := loginBody["token"].(string)
	require.True(t, ok, "login response must carry a token")
	require.NotEmpty(t, accessToken)

	user, err := repository.GetUserWithUsername(context.Background(), username)
	require.NoError(t, err)

	rec = doJSON(t, http.MethodGet, "/api/v1/users/me", accessToken, nil)
	require.Equal(t, 200, rec.Code)

	var me map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &me))

	assert.Equal(t, float64(user.UserID), me["id"])
	assert.Equal(t, "Integration User", me["name"])
	assert.Equal(t, username, me["username"])
	assert.Equal(t, "", me["avatar_url"])
	assert.NotEmpty(t, me["created_at"])

	// A deleted account must answer 404 while its token is still valid.
	_, err = store.DB.Exec(
		context.Background(),
		"DELETE FROM users WHERE username = $1",
		username,
	)
	require.NoError(t, err)

	rec = doJSON(t, http.MethodGet, "/api/v1/users/me", accessToken, nil)

	assert.Equal(t, 404, rec.Code)

	var gone map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &gone))
	assert.Equal(t, map[string]any{"error": "user_not_found"}, gone)
}

// TestGetUserFlow covers profile lookup by URL parameter: another user's
// profile, an unknown username, and a username that cannot be valid.
func TestGetUserFlow(t *testing.T) {
	requireDatabase(t)

	password := "correct horse battery staple"

	viewer := fmt.Sprintf("it_%d", time.Now().UnixNano())
	target := fmt.Sprintf("it_%d", time.Now().UnixNano()+1)
	unknown := fmt.Sprintf("it_%d", time.Now().UnixNano()+2)

	t.Cleanup(func() {
		for _, username := range []string{viewer, target} {
			_, _ = store.DB.Exec(
				context.Background(),
				"DELETE FROM users WHERE username = $1",
				username,
			)
		}
	})

	for _, username := range []string{viewer, target} {
		rec := doJSON(t, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
			"name":     "Integration User",
			"username": username,
			"password": password,
		})

		require.Equal(t, 201, rec.Code)
	}

	rec := doJSON(t, http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": viewer,
		"password": password,
	})
	require.Equal(t, 200, rec.Code)

	var loginBody map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &loginBody))

	accessToken, ok := loginBody["token"].(string)
	require.True(t, ok)
	require.NotEmpty(t, accessToken)

	targetUser, err := repository.GetUserWithUsername(context.Background(), target)
	require.NoError(t, err)

	rec = doJSON(t, http.MethodGet, "/api/v1/users/"+target, accessToken, nil)
	require.Equal(t, 200, rec.Code)

	var profile map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &profile))

	assert.Equal(t, float64(targetUser.UserID), profile["id"])
	assert.Equal(t, "Integration User", profile["name"])
	assert.Equal(t, target, profile["username"])
	assert.Equal(t, "", profile["avatar_url"])
	assert.NotEmpty(t, profile["created_at"])

	rec = doJSON(t, http.MethodGet, "/api/v1/users/"+unknown, accessToken, nil)
	require.Equal(t, 404, rec.Code)

	rec = doJSON(t, http.MethodGet, "/api/v1/users/ab", accessToken, nil)
	require.Equal(t, 400, rec.Code)

	var invalid map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &invalid))
	assert.Equal(t, map[string]any{"error": "invalid_username"}, invalid)
}
