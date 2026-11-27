package store_test

import (
	"testing"

	"github.com/coderianx/Lattice/backend/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConnectDatabase(t *testing.T) {
	// This test mutates process environment and the process-wide pool, so
	// it stays sequential and restores the pool afterwards.
	previous := store.DB

	t.Cleanup(func() {
		if store.DB != nil && store.DB != previous {
			store.DB.Close()
		}

		store.DB = previous
	})

	t.Run("missing DB_URL", func(t *testing.T) {
		t.Setenv("DB_URL", "")
		store.DB = nil

		err := store.ConnectDatabase()

		require.Error(t, err)
		assert.Equal(t, "store: DB_URL is not set in .env", err.Error())
		assert.Nil(t, store.DB)
	})

	t.Run("malformed DB_URL", func(t *testing.T) {
		t.Setenv("DB_URL", "postgres://user:password@localhost:5432/lattice?sslmode=bogus")
		store.DB = nil

		err := store.ConnectDatabase()

		require.Error(t, err)
		assert.Nil(t, store.DB)
	})

	t.Run("valid DB_URL builds a pool without contacting the server", func(t *testing.T) {
		t.Setenv("DB_URL", "postgres://user:password@127.0.0.1:5432/lattice")
		store.DB = nil

		err := store.ConnectDatabase()

		require.NoError(t, err)
		require.NotNil(t, store.DB)
	})
}
