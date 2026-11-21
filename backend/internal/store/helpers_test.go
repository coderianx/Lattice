package store_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/coderianx/Lattice/backend/internal/store"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
)

func TestIsUniqueErr(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil error", nil, false},
		{"unique violation code", &pgconn.PgError{Code: "23505"}, true},
		{"foreign key violation code", &pgconn.PgError{Code: "23503"}, false},
		{"syntax error code", &pgconn.PgError{Code: "42601"}, false},
		{"wrapped unique violation", fmt.Errorf("store: insert user: %w", &pgconn.PgError{Code: "23505"}), true},
		{"wrapped non-pg error", fmt.Errorf("boom: %w", errors.New("boom")), false},
		{"plain error", errors.New("boom"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, store.IsUniqueErr(tt.err))
		})
	}
}
