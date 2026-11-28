//go:build integration

package store_test

import (
	"context"
	"os"
	"testing"

	"github.com/coderianx/Lattice/backend/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateTables(t *testing.T) {
	if os.Getenv("DB_URL") == "" {
		t.Skip("DB_URL not set: skipping integration test")
	}

	require.NoError(t, store.ConnectDatabase())

	t.Cleanup(func() {
		store.DB.Close()
	})

	require.NoError(t, store.CreateTables())
	require.NoError(t, store.CreateTables(), "schema bootstrap must be idempotent")

	var users, refreshTokens, posts, postLikes, comments, commentsIndex *string

	err := store.DB.QueryRow(
		context.Background(),
		`
		SELECT to_regclass('users')::text,
			to_regclass('refresh_tokens')::text,
			to_regclass('posts')::text,
			to_regclass('post_likes')::text,
			to_regclass('comments')::text,
			to_regclass('idx_comments_post_id')::text
		`,
	).Scan(&users, &refreshTokens, &posts, &postLikes, &comments, &commentsIndex)

	require.NoError(t, err)
	assert.NotNil(t, users, "users table must exist")
	assert.NotNil(t, refreshTokens, "refresh_tokens table must exist")
	assert.NotNil(t, posts, "posts table must exist")
	assert.NotNil(t, postLikes, "post_likes table must exist")
	assert.NotNil(t, comments, "comments table must exist")
	assert.NotNil(t, commentsIndex, "comments post_id index must exist")
}
