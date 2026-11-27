//go:build integration

package repository_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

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

	t.Cleanup(func() {
		store.DB.Close()
	})
}

// TestUpdateUserAvatar covers the one repository path the HTTP-level
// integration suite cannot reach without calling ImageKit: storing an
// avatar URL and returning the file id it replaced.
func TestUpdateUserAvatar(t *testing.T) {
	requireDatabase(t)

	ctx := context.Background()
	username := fmt.Sprintf("repo_it_%d", time.Now().UnixNano())

	require.NoError(t, repository.InsertNewUser(ctx, "Ada Lovelace", username, "hashed-password"))

	t.Cleanup(func() {
		_, _ = store.DB.Exec(
			context.Background(),
			"DELETE FROM users WHERE username = $1",
			username,
		)
	})

	t.Run("first avatar returns no previous file id", func(t *testing.T) {
		user, err := repository.GetUserWithUsername(ctx, username)
		require.NoError(t, err)

		oldFileID, err := repository.UpdateUserAvatar(
			ctx,
			user.UserID,
			"https://cdn.example/first.png",
			"file_first",
		)

		require.NoError(t, err)
		assert.Empty(t, oldFileID)

		profile, err := repository.GetUserWithID(ctx, user.UserID)
		require.NoError(t, err)
		assert.Equal(t, "https://cdn.example/first.png", profile.AvatarURL)
	})

	t.Run("replacing an avatar returns the previous file id", func(t *testing.T) {
		user, err := repository.GetUserWithUsername(ctx, username)
		require.NoError(t, err)

		oldFileID, err := repository.UpdateUserAvatar(
			ctx,
			user.UserID,
			"https://cdn.example/second.png",
			"file_second",
		)

		require.NoError(t, err)
		assert.Equal(t, "file_first", oldFileID)

		profile, err := repository.GetUserProfileWithUsername(ctx, username)
		require.NoError(t, err)
		assert.Equal(t, "https://cdn.example/second.png", profile.AvatarURL)
	})

	t.Run("unknown user is an error", func(t *testing.T) {
		_, err := repository.UpdateUserAvatar(
			ctx,
			-1,
			"https://cdn.example/ghost.png",
			"file_ghost",
		)

		require.Error(t, err)
	})
}
