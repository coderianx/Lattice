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

	// The JWT signing key is not on the test process environment: .env is
	// only loaded by main. Give the flows a stable key to sign with.
	t.Setenv("JWT_SECRET", "integration-test-secret")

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

	handlers.APIRouter(nil).ServeHTTP(rec, req)

	return rec
}

func login(t *testing.T, username, password string) string {
	t.Helper()

	rec := doJSON(t, http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": username,
		"password": password,
	})

	require.Equal(t, 200, rec.Code)

	var body map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	token, ok := body["token"].(string)

	require.True(t, ok)
	require.NotEmpty(t, token)

	return token
}

func createPost(t *testing.T, token, content string) {
	t.Helper()

	rec := doJSON(t, http.MethodPost, "/api/v1/posts", token, map[string]any{
		"content": content,
		"tags":    []string{"go"},
	})

	require.Equal(t, 201, rec.Code)
}

func registerUser(t *testing.T, username, password string) {
	t.Helper()

	rec := doJSON(t, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"name":     "Integration User",
		"username": username,
		"password": password,
	})

	require.Equal(t, 201, rec.Code)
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

	registerUser(t, username, password)

	rec := doJSON(t, http.MethodPost, "/api/v1/auth/login", "", map[string]any{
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

	registerUser(t, viewer, password)
	registerUser(t, target, password)

	accessToken := login(t, viewer, password)

	targetUser, err := repository.GetUserWithUsername(context.Background(), target)
	require.NoError(t, err)

	rec := doJSON(t, http.MethodGet, "/api/v1/users/"+target, accessToken, nil)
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

// TestDeletePostFlow covers post deletion through the real router:
// unauthorized attempts, deleting your own post, replaying the delete,
// another user's post answering the same 404, and malformed ids.
func TestDeletePostFlow(t *testing.T) {
	requireDatabase(t)

	password := "correct horse battery staple"

	owner := fmt.Sprintf("it_%d", time.Now().UnixNano())
	stranger := fmt.Sprintf("it_%d", time.Now().UnixNano()+1)

	t.Cleanup(func() {
		for _, username := range []string{owner, stranger} {
			_, _ = store.DB.Exec(
				context.Background(),
				"DELETE FROM users WHERE username = $1",
				username,
			)
		}
	})

	registerUser(t, owner, password)
	registerUser(t, stranger, password)

	ownerToken := login(t, owner, password)
	strangerToken := login(t, stranger, password)

	ownerUser, err := repository.GetUserWithUsername(context.Background(), owner)
	require.NoError(t, err)

	insertPost := func() int64 {
		var postID int64

		err := store.DB.QueryRow(
			context.Background(),
			`
			INSERT INTO posts(user_id,content,tags)
			VALUES ($1,$2,$3)
			RETURNING id
			`,
			ownerUser.UserID,
			"integration post",
			[]string{"go"},
		).Scan(&postID)

		require.NoError(t, err)

		return postID
	}

	firstPost := insertPost()
	secondPost := insertPost()

	// Without a token the middleware answers before the handler runs.
	rec := doJSON(t, http.MethodDelete, fmt.Sprintf("/api/v1/posts/%d", firstPost), "", nil)
	require.Equal(t, 401, rec.Code)

	var unauthorized map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &unauthorized))
	assert.Equal(t, map[string]any{"error": "invalid_token"}, unauthorized)

	// Deleting someone else's post answers the same 404 as an unknown post.
	rec = doJSON(t, http.MethodDelete, fmt.Sprintf("/api/v1/posts/%d", secondPost), strangerToken, nil)
	require.Equal(t, 404, rec.Code)

	var notYours map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &notYours))
	assert.Equal(t, map[string]any{"error": "post_not_found"}, notYours)

	// The rejected delete must have touched nothing.
	var remaining int

	err = store.DB.QueryRow(
		context.Background(),
		"SELECT COUNT(*) FROM posts WHERE id = $1",
		secondPost,
	).Scan(&remaining)
	require.NoError(t, err)
	assert.Equal(t, 1, remaining)

	// The owner deletes their own post.
	rec = doJSON(t, http.MethodDelete, fmt.Sprintf("/api/v1/posts/%d", firstPost), ownerToken, nil)
	require.Equal(t, 200, rec.Code)

	var deleted map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &deleted))
	assert.Equal(t, map[string]any{"error": "post_deleted"}, deleted)

	// A replayed delete finds nothing.
	rec = doJSON(t, http.MethodDelete, fmt.Sprintf("/api/v1/posts/%d", firstPost), ownerToken, nil)
	require.Equal(t, 404, rec.Code)

	// Malformed ids never reach the database.
	rec = doJSON(t, http.MethodDelete, "/api/v1/posts/abc", ownerToken, nil)
	require.Equal(t, 400, rec.Code)

	var malformed map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &malformed))
	assert.Equal(t, map[string]any{"error": "invalid_post_id"}, malformed)

	rec = doJSON(t, http.MethodDelete, "/api/v1/posts/0", ownerToken, nil)
	require.Equal(t, 400, rec.Code)
}

// TestListMyPostsFlow creates posts through the real endpoint and reads
// them back: newest first, scoped to the owner, and paginated.
func TestListMyPostsFlow(t *testing.T) {
	requireDatabase(t)

	password := "correct horse battery staple"

	owner := fmt.Sprintf("it_%d", time.Now().UnixNano())
	stranger := fmt.Sprintf("it_%d", time.Now().UnixNano()+1)

	t.Cleanup(func() {
		for _, username := range []string{owner, stranger} {
			_, _ = store.DB.Exec(
				context.Background(),
				"DELETE FROM users WHERE username = $1",
				username,
			)
		}
	})

	registerUser(t, owner, password)
	registerUser(t, stranger, password)

	ownerToken := login(t, owner, password)
	strangerToken := login(t, stranger, password)

	createPost(t, ownerToken, "first post")
	createPost(t, ownerToken, "second post")
	createPost(t, strangerToken, "stranger post")

	ownerUser, err := repository.GetUserWithUsername(context.Background(), owner)
	require.NoError(t, err)

	// The list is the owner's only: newest first, stranger post absent.
	rec := doJSON(t, http.MethodGet, "/api/v1/posts", ownerToken, nil)
	require.Equal(t, 200, rec.Code)

	var body map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	rawPosts, ok := body["posts"].([]any)
	require.True(t, ok)
	require.Len(t, rawPosts, 2)

	first, ok := rawPosts[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "second post", first["content"])
	assert.Equal(t, float64(ownerUser.UserID), first["user_id"])
	assert.Equal(t, owner, first["username"])

	second, ok := rawPosts[1].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "first post", second["content"])

	// limit=1 returns only the newest post.
	rec = doJSON(t, http.MethodGet, "/api/v1/posts?limit=1", ownerToken, nil)
	require.Equal(t, 200, rec.Code)

	var limited map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &limited))

	limitedPosts, ok := limited["posts"].([]any)
	require.True(t, ok)
	require.Len(t, limitedPosts, 1)

	firstLimited, ok := limitedPosts[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "second post", firstLimited["content"])

	// offset=1 skips the newest post.
	rec = doJSON(t, http.MethodGet, "/api/v1/posts?limit=1&offset=1", ownerToken, nil)
	require.Equal(t, 200, rec.Code)

	var offsetBody map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &offsetBody))

	offsetPosts, ok := offsetBody["posts"].([]any)
	require.True(t, ok)
	require.Len(t, offsetPosts, 1)

	firstOffset, ok := offsetPosts[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "first post", firstOffset["content"])

	// Without a token the middleware answers before the handler runs.
	rec = doJSON(t, http.MethodGet, "/api/v1/posts", "", nil)
	require.Equal(t, 401, rec.Code)
}

// TestListPostsByUsernameFlow reads another user's posts by username
// through the real router, plus the unknown-user and invalid-name paths.
func TestListPostsByUsernameFlow(t *testing.T) {
	requireDatabase(t)

	password := "correct horse battery staple"

	owner := fmt.Sprintf("it_%d", time.Now().UnixNano())
	stranger := fmt.Sprintf("it_%d", time.Now().UnixNano()+1)
	unknown := fmt.Sprintf("it_%d", time.Now().UnixNano()+2)

	t.Cleanup(func() {
		for _, username := range []string{owner, stranger} {
			_, _ = store.DB.Exec(
				context.Background(),
				"DELETE FROM users WHERE username = $1",
				username,
			)
		}
	})

	registerUser(t, owner, password)
	registerUser(t, stranger, password)

	ownerToken := login(t, owner, password)
	strangerToken := login(t, stranger, password)

	createPost(t, ownerToken, "first post")
	createPost(t, ownerToken, "second post")
	createPost(t, strangerToken, "stranger post")

	ownerUser, err := repository.GetUserWithUsername(context.Background(), owner)
	require.NoError(t, err)

	// The stranger lists the owner's posts by username.
	rec := doJSON(t, http.MethodGet, "/api/v1/posts/user/"+owner, strangerToken, nil)
	require.Equal(t, 200, rec.Code)

	var body map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	rawPosts, ok := body["posts"].([]any)
	require.True(t, ok)
	require.Len(t, rawPosts, 2)

	first, ok := rawPosts[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "second post", first["content"])
	assert.Equal(t, float64(ownerUser.UserID), first["user_id"])
	assert.Equal(t, owner, first["username"])

	second, ok := rawPosts[1].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "first post", second["content"])
	assert.Equal(t, float64(ownerUser.UserID), second["user_id"])
	assert.Equal(t, owner, second["username"])

	// An unknown username answers user_not_found.
	rec = doJSON(t, http.MethodGet, "/api/v1/posts/user/"+unknown, strangerToken, nil)
	require.Equal(t, 404, rec.Code)

	var unknownBody map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &unknownBody))
	assert.Equal(t, map[string]any{"error": "user_not_found"}, unknownBody)

	// A username that cannot be valid is rejected before the lookup.
	rec = doJSON(t, http.MethodGet, "/api/v1/posts/user/ab", strangerToken, nil)
	require.Equal(t, 400, rec.Code)

	// Without a token the middleware answers before the handler runs.
	rec = doJSON(t, http.MethodGet, "/api/v1/posts/user/"+owner, "", nil)
	require.Equal(t, 401, rec.Code)
}

// TestLatestPostsFlow creates posts from two accounts and reads the
// global latest feed: newest first across all users.
func TestLatestPostsFlow(t *testing.T) {
	requireDatabase(t)

	password := "correct horse battery staple"

	owner := fmt.Sprintf("it_%d", time.Now().UnixNano())
	stranger := fmt.Sprintf("it_%d", time.Now().UnixNano()+1)

	t.Cleanup(func() {
		for _, username := range []string{owner, stranger} {
			_, _ = store.DB.Exec(
				context.Background(),
				"DELETE FROM users WHERE username = $1",
				username,
			)
		}
	})

	registerUser(t, owner, password)
	registerUser(t, stranger, password)

	ownerToken := login(t, owner, password)
	strangerToken := login(t, stranger, password)

	createPost(t, ownerToken, "first post")
	createPost(t, ownerToken, "second post")
	createPost(t, strangerToken, "third post")

	strangerUser, err := repository.GetUserWithUsername(context.Background(), stranger)
	require.NoError(t, err)

	// The feed spans all users, newest first: the stranger's post is
	// included alongside the owner's.
	rec := doJSON(t, http.MethodGet, "/api/v1/posts/latest", strangerToken, nil)
	require.Equal(t, 200, rec.Code)

	var body map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	rawPosts, ok := body["posts"].([]any)
	require.True(t, ok)
	require.GreaterOrEqual(t, len(rawPosts), 3)

	first, ok := rawPosts[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "third post", first["content"])
	assert.Equal(t, float64(strangerUser.UserID), first["user_id"])
	assert.Equal(t, stranger, first["username"])

	second, ok := rawPosts[1].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "second post", second["content"])

	third, ok := rawPosts[2].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "first post", third["content"])

	// Without a token the middleware answers before the handler runs.
	rec = doJSON(t, http.MethodGet, "/api/v1/posts/latest", "", nil)
	require.Equal(t, 401, rec.Code)
}

// TestGetPostByIdFlow creates a post through the real endpoint and reads
// it back by id: content, author identity, unknown id, and malformed id.
func TestGetPostByIdFlow(t *testing.T) {
	requireDatabase(t)

	password := "correct horse battery staple"

	owner := fmt.Sprintf("it_%d", time.Now().UnixNano())

	t.Cleanup(func() {
		_, _ = store.DB.Exec(
			context.Background(),
			"DELETE FROM users WHERE username = $1",
			owner,
		)
	})

	registerUser(t, owner, password)

	token := login(t, owner, password)

	ownerUser, err := repository.GetUserWithUsername(context.Background(), owner)
	require.NoError(t, err)

	createPost(t, token, "integration post")

	var postID int64

	err = store.DB.QueryRow(
		context.Background(),
		"SELECT id FROM posts WHERE user_id = $1 AND content = $2",
		ownerUser.UserID,
		"integration post",
	).Scan(&postID)
	require.NoError(t, err)

	rec := doJSON(t, http.MethodGet, fmt.Sprintf("/api/v1/posts/%d", postID), token, nil)
	require.Equal(t, 200, rec.Code)

	var body map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, float64(postID), body["id"])
	assert.Equal(t, float64(ownerUser.UserID), body["user_id"])
	assert.Equal(t, owner, body["username"])
	assert.Equal(t, "integration post", body["content"])
	assert.NotEmpty(t, body["created_at"])

	// Unknown id answers post_not_found.
	rec = doJSON(t, http.MethodGet, "/api/v1/posts/999999999", token, nil)
	require.Equal(t, 404, rec.Code)

	var notFound map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &notFound))
	assert.Equal(t, map[string]any{"error": "post_not_found"}, notFound)

	// Malformed ids never reach the database.
	rec = doJSON(t, http.MethodGet, "/api/v1/posts/abc", token, nil)
	require.Equal(t, 400, rec.Code)

	var malformed map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &malformed))
	assert.Equal(t, map[string]any{"error": "invalid_post_id"}, malformed)

	// Without a token the middleware answers before the handler runs.
	rec = doJSON(t, http.MethodGet, fmt.Sprintf("/api/v1/posts/%d", postID), "", nil)
	require.Equal(t, 401, rec.Code)
}

// TestPostLikesFlow covers the like endpoints through the real router:
// liking a post, the like status, the duplicate-like conflict, unliking,
// the not-liked conflict, the like_count carried on the post, and the
// unknown-post answer shared by all three endpoints.
func TestPostLikesFlow(t *testing.T) {
	requireDatabase(t)

	password := "correct horse battery staple"

	owner := fmt.Sprintf("it_%d", time.Now().UnixNano())
	stranger := fmt.Sprintf("it_%d", time.Now().UnixNano()+1)

	t.Cleanup(func() {
		for _, username := range []string{owner, stranger} {
			_, _ = store.DB.Exec(
				context.Background(),
				"DELETE FROM users WHERE username = $1",
				username,
			)
		}
	})

	registerUser(t, owner, password)
	registerUser(t, stranger, password)

	ownerToken := login(t, owner, password)
	strangerToken := login(t, stranger, password)

	ownerUser, err := repository.GetUserWithUsername(context.Background(), owner)
	require.NoError(t, err)

	var postID int64

	err = store.DB.QueryRow(
		context.Background(),
		`
		INSERT INTO posts(user_id,content,tags)
		VALUES ($1,$2,$3)
		RETURNING id
		`,
		ownerUser.UserID,
		"likes flow post",
		[]string{"go"},
	).Scan(&postID)
	require.NoError(t, err)

	// Without a token the middleware answers before the handler runs.
	rec := doJSON(t, http.MethodPost, fmt.Sprintf("/api/v1/posts/%d/like", postID), "", nil)
	require.Equal(t, 401, rec.Code)

	// The stranger likes the owner's post.
	rec = doJSON(t, http.MethodPost, fmt.Sprintf("/api/v1/posts/%d/like", postID), strangerToken, nil)
	require.Equal(t, 200, rec.Code)

	var liked map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &liked))
	assert.Equal(t, map[string]any{"message": "post_liked"}, liked)

	// The status endpoint reports the stored like.
	rec = doJSON(t, http.MethodGet, fmt.Sprintf("/api/v1/posts/%d/like", postID), strangerToken, nil)
	require.Equal(t, 200, rec.Code)

	var status map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &status))
	assert.Equal(t, map[string]any{"liked": true}, status)

	// The like is visible as the post's like_count.
	rec = doJSON(t, http.MethodGet, fmt.Sprintf("/api/v1/posts/%d", postID), ownerToken, nil)
	require.Equal(t, 200, rec.Code)

	var postBody map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &postBody))
	assert.Equal(t, float64(1), postBody["like_count"])

	// A second like of the same post conflicts.
	rec = doJSON(t, http.MethodPost, fmt.Sprintf("/api/v1/posts/%d/like", postID), strangerToken, nil)
	require.Equal(t, 409, rec.Code)

	var duplicate map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &duplicate))
	assert.Equal(t, map[string]any{"error": "post_already_liked"}, duplicate)

	// The stranger takes the like back.
	rec = doJSON(t, http.MethodDelete, fmt.Sprintf("/api/v1/posts/%d/like", postID), strangerToken, nil)
	require.Equal(t, 200, rec.Code)

	var unliked map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &unliked))
	assert.Equal(t, map[string]any{"message": "post_unliked"}, unliked)

	// The status reflects the removal, and so does the post.
	rec = doJSON(t, http.MethodGet, fmt.Sprintf("/api/v1/posts/%d/like", postID), strangerToken, nil)
	require.Equal(t, 200, rec.Code)

	var afterUnlike map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &afterUnlike))
	assert.Equal(t, map[string]any{"liked": false}, afterUnlike)

	rec = doJSON(t, http.MethodGet, fmt.Sprintf("/api/v1/posts/%d", postID), ownerToken, nil)
	require.Equal(t, 200, rec.Code)

	var afterUnlikePost map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &afterUnlikePost))
	assert.Equal(t, float64(0), afterUnlikePost["like_count"])

	// Removing a like that was never stored conflicts.
	rec = doJSON(t, http.MethodDelete, fmt.Sprintf("/api/v1/posts/%d/like", postID), strangerToken, nil)
	require.Equal(t, 409, rec.Code)

	var notLiked map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &notLiked))
	assert.Equal(t, map[string]any{"error": "post_not_liked"}, notLiked)

	// An unknown post answers post_not_found on every like endpoint.
	rec = doJSON(t, http.MethodPost, "/api/v1/posts/999999999/like", strangerToken, nil)
	require.Equal(t, 404, rec.Code)

	var unknownPost map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &unknownPost))
	assert.Equal(t, map[string]any{"error": "post_not_found"}, unknownPost)

	rec = doJSON(t, http.MethodGet, "/api/v1/posts/999999999/like", strangerToken, nil)
	require.Equal(t, 404, rec.Code)

	rec = doJSON(t, http.MethodDelete, "/api/v1/posts/999999999/like", strangerToken, nil)
	require.Equal(t, 404, rec.Code)

	// Malformed ids never reach the database.
	rec = doJSON(t, http.MethodPost, "/api/v1/posts/abc/like", strangerToken, nil)
	require.Equal(t, 400, rec.Code)
}

// TestCommentsFlow walks the comment endpoints through the real router:
// a root comment, a reply to it, a rejected reply-to-reply, a parent
// from another post, the flat newest-first list, the post's
// comment_count, deletion ownership, and the SET NULL promotion that
// keeps a reply alive as a top-level comment after its parent is gone.
func TestCommentsFlow(t *testing.T) {
	requireDatabase(t)

	password := "correct horse battery staple"

	owner := fmt.Sprintf("it_%d", time.Now().UnixNano())
	stranger := fmt.Sprintf("it_%d", time.Now().UnixNano()+1)

	t.Cleanup(func() {
		for _, username := range []string{owner, stranger} {
			_, _ = store.DB.Exec(
				context.Background(),
				"DELETE FROM users WHERE username = $1",
				username,
			)
		}
	})

	registerUser(t, owner, password)
	registerUser(t, stranger, password)

	ownerToken := login(t, owner, password)
	strangerToken := login(t, stranger, password)

	ownerUser, err := repository.GetUserWithUsername(context.Background(), owner)
	require.NoError(t, err)

	insertPost := func() int64 {
		var postID int64

		err := store.DB.QueryRow(
			context.Background(),
			`
			INSERT INTO posts(user_id,content,tags)
			VALUES ($1,$2,$3)
			RETURNING id
			`,
			ownerUser.UserID,
			"comment flow post",
			[]string{"go"},
		).Scan(&postID)

		require.NoError(t, err)

		return postID
	}

	postID := insertPost()
	otherPostID := insertPost()

	// Without a token the middleware answers before the handler runs.
	rec := doJSON(t, http.MethodPost, fmt.Sprintf("/api/v1/posts/%d/comments", postID), "", map[string]any{
		"content": "first comment",
	})
	require.Equal(t, 401, rec.Code)

	// The stranger leaves a root comment.
	rec = doJSON(t, http.MethodPost, fmt.Sprintf("/api/v1/posts/%d/comments", postID), strangerToken, map[string]any{
		"content": "first comment",
	})
	require.Equal(t, 201, rec.Code)

	var rootCommentID int64

	err = store.DB.QueryRow(
		context.Background(),
		"SELECT id FROM comments WHERE post_id = $1 AND parent_comment_id IS NULL AND content = $2",
		postID,
		"first comment",
	).Scan(&rootCommentID)
	require.NoError(t, err)

	// The post owner replies to the root comment.
	rec = doJSON(t, http.MethodPost, fmt.Sprintf("/api/v1/posts/%d/comments", postID), ownerToken, map[string]any{
		"content":           "reply to first",
		"parent_comment_id": rootCommentID,
	})
	require.Equal(t, 201, rec.Code)

	var replyCommentID int64

	err = store.DB.QueryRow(
		context.Background(),
		"SELECT id FROM comments WHERE post_id = $1 AND parent_comment_id = $2",
		postID,
		rootCommentID,
	).Scan(&replyCommentID)
	require.NoError(t, err)

	// A reply to the reply is rejected: one level is the maximum.
	rec = doJSON(t, http.MethodPost, fmt.Sprintf("/api/v1/posts/%d/comments", postID), strangerToken, map[string]any{
		"content":           "reply to reply",
		"parent_comment_id": replyCommentID,
	})
	require.Equal(t, 400, rec.Code)

	var nested map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &nested))
	assert.Equal(t, map[string]any{"error": "invalid_parent_comment_id"}, nested)

	// A parent from another post is invalid on this post.
	rec = doJSON(t, http.MethodPost, fmt.Sprintf("/api/v1/posts/%d/comments", otherPostID), strangerToken, map[string]any{
		"content":           "wrong post parent",
		"parent_comment_id": rootCommentID,
	})
	require.Equal(t, 400, rec.Code)

	// An unknown post answers post_not_found.
	rec = doJSON(t, http.MethodPost, "/api/v1/posts/999999999/comments", strangerToken, map[string]any{
		"content": "hello",
	})
	require.Equal(t, 404, rec.Code)

	var unknownPost map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &unknownPost))
	assert.Equal(t, map[string]any{"error": "post_not_found"}, unknownPost)

	// Empty content is rejected before the database.
	rec = doJSON(t, http.MethodPost, fmt.Sprintf("/api/v1/posts/%d/comments", postID), strangerToken, map[string]any{
		"content": "   ",
	})
	require.Equal(t, 400, rec.Code)

	// Malformed ids never reach the database.
	rec = doJSON(t, http.MethodPost, "/api/v1/posts/abc/comments", strangerToken, map[string]any{
		"content": "hello",
	})
	require.Equal(t, 400, rec.Code)

	// The list is flat and newest first; the reply carries its parent.
	rec = doJSON(t, http.MethodGet, fmt.Sprintf("/api/v1/posts/%d/comments", postID), strangerToken, nil)
	require.Equal(t, 200, rec.Code)

	var body map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	rawComments, ok := body["comments"].([]any)
	require.True(t, ok)
	require.Len(t, rawComments, 2)

	first, ok := rawComments[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, float64(replyCommentID), first["id"])
	assert.Equal(t, "reply to first", first["content"])
	assert.Equal(t, float64(rootCommentID), first["parent_comment_id"])
	assert.Equal(t, owner, first["username"])

	second, ok := rawComments[1].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, float64(rootCommentID), second["id"])
	assert.Equal(t, "first comment", second["content"])
	assert.Nil(t, second["parent_comment_id"])
	assert.Equal(t, stranger, second["username"])

	// limit=1 returns only the newest comment.
	rec = doJSON(t, http.MethodGet, fmt.Sprintf("/api/v1/posts/%d/comments?limit=1", postID), strangerToken, nil)
	require.Equal(t, 200, rec.Code)

	var limited map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &limited))

	limitedComments, ok := limited["comments"].([]any)
	require.True(t, ok)
	require.Len(t, limitedComments, 1)

	limitedFirst, ok := limitedComments[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "reply to first", limitedFirst["content"])

	// The post carries the number of its comments.
	rec = doJSON(t, http.MethodGet, fmt.Sprintf("/api/v1/posts/%d", postID), ownerToken, nil)
	require.Equal(t, 200, rec.Code)

	var postBody map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &postBody))
	assert.Equal(t, float64(2), postBody["comment_count"])

	// Deleting someone else's comment answers the same 404 as unknown.
	rec = doJSON(t, http.MethodDelete, fmt.Sprintf("/api/v1/posts/%d/comments/%d", postID, rootCommentID), ownerToken, nil)
	require.Equal(t, 404, rec.Code)

	var notYours map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &notYours))
	assert.Equal(t, map[string]any{"error": "comment_not_found"}, notYours)

	// The stranger deletes their own root comment; the owner's reply
	// survives and is promoted to a top-level comment.
	rec = doJSON(t, http.MethodDelete, fmt.Sprintf("/api/v1/posts/%d/comments/%d", postID, rootCommentID), strangerToken, nil)
	require.Equal(t, 200, rec.Code)

	var deleted map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &deleted))
	assert.Equal(t, map[string]any{"message": "comment_deleted"}, deleted)

	rec = doJSON(t, http.MethodGet, fmt.Sprintf("/api/v1/posts/%d/comments", postID), ownerToken, nil)
	require.Equal(t, 200, rec.Code)

	var afterDelete map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &afterDelete))

	afterComments, ok := afterDelete["comments"].([]any)
	require.True(t, ok)
	require.Len(t, afterComments, 1)

	promoted, ok := afterComments[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "reply to first", promoted["content"])
	assert.Nil(t, promoted["parent_comment_id"])

	// The promotion also shows in the post's comment_count.
	rec = doJSON(t, http.MethodGet, fmt.Sprintf("/api/v1/posts/%d", postID), ownerToken, nil)
	require.Equal(t, 200, rec.Code)

	var promotedPostBody map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &promotedPostBody))
	assert.Equal(t, float64(1), promotedPostBody["comment_count"])

	// A replayed delete finds nothing.
	rec = doJSON(t, http.MethodDelete, fmt.Sprintf("/api/v1/posts/%d/comments/%d", postID, rootCommentID), strangerToken, nil)
	require.Equal(t, 404, rec.Code)

	// Malformed comment ids never reach the database.
	rec = doJSON(t, http.MethodDelete, fmt.Sprintf("/api/v1/posts/%d/comments/abc", postID), strangerToken, nil)
	require.Equal(t, 400, rec.Code)

	// The other post's comment list is empty, not null.
	rec = doJSON(t, http.MethodGet, fmt.Sprintf("/api/v1/posts/%d/comments", otherPostID), strangerToken, nil)
	require.Equal(t, 200, rec.Code)

	var emptyBody map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &emptyBody))

	emptyComments, ok := emptyBody["comments"].([]any)
	require.True(t, ok)
	assert.Empty(t, emptyComments)

	// Deleting the post takes its comments along (ON DELETE CASCADE): no
	// orphaned rows stay behind and the comment list answers
	// post_not_found afterwards.
	rec = doJSON(t, http.MethodDelete, fmt.Sprintf("/api/v1/posts/%d", postID), ownerToken, nil)
	require.Equal(t, 200, rec.Code)

	var remaining int

	err = store.DB.QueryRow(
		context.Background(),
		"SELECT COUNT(*) FROM comments WHERE post_id = $1",
		postID,
	).Scan(&remaining)
	require.NoError(t, err)
	assert.Equal(t, 0, remaining)

	rec = doJSON(t, http.MethodGet, fmt.Sprintf("/api/v1/posts/%d/comments", postID), ownerToken, nil)
	require.Equal(t, 404, rec.Code)

	var gone map[string]any

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &gone))
	assert.Equal(t, map[string]any{"error": "post_not_found"}, gone)

	// Without a token the list is unreachable.
	rec = doJSON(t, http.MethodGet, fmt.Sprintf("/api/v1/posts/%d/comments", postID), "", nil)
	require.Equal(t, 401, rec.Code)
}
