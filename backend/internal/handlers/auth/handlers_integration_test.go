//go:build integration

package auth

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

	"github.com/coderianx/Lattice/backend/internal/repository"
	"github.com/coderianx/Lattice/backend/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// requireDatabase connects to the Postgres instance described by DB_URL and
// creates the tables. Tests skip instead of failing when DB_URL is unset, so
// the suite never requires a database unless it is explicitly opted into via
// the integration build tag.
func requireDatabase(t *testing.T) {
	t.Helper()

	// The JWT signing key is not on the test process environment: .env is
	// only loaded by main. Give the flows a stable key to sign with.
	t.Setenv("JWT_SECRET", "integration-test-secret")

	if os.Getenv("DB_URL") == "" {
		t.Skip("DB_URL not set: skipping integration test")
	}

	require.NoError(t, store.ConnectDatabase())
	require.NoError(t, store.CreateTables())
}

func uniqueUsername() string {
	return fmt.Sprintf("it_%d", time.Now().UnixNano())
}

// deleteUser cascades to the user's refresh tokens.
func deleteUser(t *testing.T, username string) {
	t.Helper()

	t.Cleanup(func() {
		_, _ = store.DB.Exec(
			context.Background(),
			"DELETE FROM users WHERE username = $1",
			username,
		)
	})
}

// callHandler invokes a handler directly with a JSON request body. A string
// body is sent raw, which lets tests exercise malformed-JSON handling.
func callHandler(t *testing.T, handler http.HandlerFunc, target string, body any) *httptest.ResponseRecorder {
	t.Helper()

	var payload []byte

	if raw, ok := body.(string); ok {
		payload = []byte(raw)
	} else {
		var err error

		payload, err = json.Marshal(body)
		require.NoError(t, err)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, target, bytes.NewReader(payload))

	handler(rec, req)

	return rec
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	var body map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	return body
}

// TestRegisterLoginRefreshFlow walks the full happy path: register, login,
// refresh, then refresh again with the rotated token. The old refresh token
// must be single-use: replaying it has to fail.
func TestRegisterLoginRefreshFlow(t *testing.T) {
	requireDatabase(t)

	username := uniqueUsername()
	password := "correct horse battery staple"

	deleteUser(t, username)

	rec := callHandler(t, RegisterHandler, "/auth/register", map[string]any{
		"name":     "Integration User",
		"username": username,
		"password": password,
	})

	require.Equal(t, 201, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.Equal(t, map[string]any{"error": "user_registered"}, decodeBody(t, rec))

	rec = callHandler(t, LoginHandler, "/auth/login", map[string]any{
		"username": username,
		"password": password,
	})

	require.Equal(t, 200, rec.Code)

	loginBody := decodeBody(t, rec)

	firstRefresh, ok := loginBody["refresh_token"].(string)
	require.True(t, ok, "login response must carry a refresh_token")
	require.NotEmpty(t, firstRefresh)

	firstAccess, ok := loginBody["token"].(string)
	require.True(t, ok, "login response must carry a token")
	require.NotEmpty(t, firstAccess)

	rec = callHandler(t, RefreshHandler, "/auth/refresh", map[string]any{
		"refresh_token": firstRefresh,
	})

	require.Equal(t, 200, rec.Code)

	refreshBody := decodeBody(t, rec)

	secondRefresh, ok := refreshBody["refresh_token"].(string)
	require.True(t, ok, "refresh response must carry a refresh_token")
	require.NotEmpty(t, secondRefresh)
	assert.NotEqual(t, firstRefresh, secondRefresh, "rotation must issue a new refresh token")
	assert.NotEmpty(t, refreshBody["token"], "refresh response must carry a new access token")

	// The rotated token keeps working.
	rec = callHandler(t, RefreshHandler, "/auth/refresh", map[string]any{
		"refresh_token": secondRefresh,
	})

	assert.Equal(t, 200, rec.Code)

	// The consumed token must not work a second time.
	rec = callHandler(t, RefreshHandler, "/auth/refresh", map[string]any{
		"refresh_token": firstRefresh,
	})

	assert.Equal(t, 401, rec.Code)
	assert.Equal(t, map[string]any{"error": "invalid_refresh_token"}, decodeBody(t, rec))
}

func TestRegisterHandler_MalformedJSON(t *testing.T) {
	requireDatabase(t)

	rec := callHandler(t, RegisterHandler, "/auth/register", "{not-json")

	assert.Equal(t, 400, rec.Code)
	assert.Equal(t, map[string]any{"error": "invalid_request"}, decodeBody(t, rec))
}

func TestRegisterHandler_InvalidUsername(t *testing.T) {
	requireDatabase(t)

	rec := callHandler(t, RegisterHandler, "/auth/register", map[string]any{
		"name":     "Integration User",
		"username": "ab",
		"password": "correct horse battery staple",
	})

	assert.Equal(t, 400, rec.Code)
	assert.Equal(t, map[string]any{"error": "invalid_username"}, decodeBody(t, rec))
}

func TestRegisterHandler_TakenUsername(t *testing.T) {
	requireDatabase(t)

	username := uniqueUsername()
	deleteUser(t, username)

	body := map[string]any{
		"name":     "Integration User",
		"username": username,
		"password": "correct horse battery staple",
	}

	rec := callHandler(t, RegisterHandler, "/auth/register", body)
	require.Equal(t, 201, rec.Code)

	rec = callHandler(t, RegisterHandler, "/auth/register", body)

	assert.Equal(t, 409, rec.Code)
	assert.Equal(t, map[string]any{"error": "username_already_taken"}, decodeBody(t, rec))
}

func TestLoginHandler_WrongPassword(t *testing.T) {
	requireDatabase(t)

	username := uniqueUsername()
	password := "correct horse battery staple"

	deleteUser(t, username)

	rec := callHandler(t, RegisterHandler, "/auth/register", map[string]any{
		"name":     "Integration User",
		"username": username,
		"password": password,
	})
	require.Equal(t, 201, rec.Code)

	rec = callHandler(t, LoginHandler, "/auth/login", map[string]any{
		"username": username,
		"password": "wrong horse",
	})

	assert.Equal(t, 401, rec.Code)
	assert.Equal(t, map[string]any{"error": "invalid_credentials"}, decodeBody(t, rec))
}

func TestLoginHandler_UnknownUser(t *testing.T) {
	requireDatabase(t)

	rec := callHandler(t, LoginHandler, "/auth/login", map[string]any{
		"username": uniqueUsername(),
		"password": "correct horse battery staple",
	})

	assert.Equal(t, 401, rec.Code)
	assert.Equal(t, map[string]any{"error": "invalid_credentials"}, decodeBody(t, rec))
}

func TestRefreshHandler_UnknownToken(t *testing.T) {
	requireDatabase(t)

	rec := callHandler(t, RefreshHandler, "/auth/refresh", map[string]any{
		"refresh_token": "never-issued-token",
	})

	assert.Equal(t, 401, rec.Code)
	assert.Equal(t, map[string]any{"error": "invalid_refresh_token"}, decodeBody(t, rec))
}

// TestRefreshHandler_ExpiredToken proves that presenting an expired token is
// rejected and that the row is cleaned up as a side effect of consumption.
func TestRefreshHandler_ExpiredToken(t *testing.T) {
	requireDatabase(t)

	username := uniqueUsername()
	password := "correct horse battery staple"

	deleteUser(t, username)

	rec := callHandler(t, RegisterHandler, "/auth/register", map[string]any{
		"name":     "Integration User",
		"username": username,
		"password": password,
	})
	require.Equal(t, 201, rec.Code)

	user, err := repository.GetUserWithUsername(context.Background(), username)
	require.NoError(t, err)

	token := "expired-integration-token"
	tokenHash := hashRefreshToken(token)

	_, err = store.DB.Exec(
		context.Background(),
		`
		INSERT INTO refresh_tokens(user_id,token_hash,expires_at)
		VALUES ($1,$2,$3)
		`,
		user.UserID,
		tokenHash,
		time.Now().Add(-time.Hour),
	)
	require.NoError(t, err)

	rec = callHandler(t, RefreshHandler, "/auth/refresh", map[string]any{
		"refresh_token": token,
	})

	assert.Equal(t, 401, rec.Code)
	assert.Equal(t, map[string]any{"error": "invalid_refresh_token"}, decodeBody(t, rec))

	var remaining int

	err = store.DB.QueryRow(
		context.Background(),
		"SELECT COUNT(*) FROM refresh_tokens WHERE token_hash = $1",
		tokenHash,
	).Scan(&remaining)
	require.NoError(t, err)

	assert.Zero(t, remaining, "expired token must be deleted when presented")
}
