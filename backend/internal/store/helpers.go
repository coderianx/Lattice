package store

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// uniqueViolationCode is the PostgreSQL SQLSTATE code for unique constraint violations.
const uniqueViolationCode = "23505"

// IsUniqueErr reports whether err is a PostgreSQL unique-constraint
// violation (SQLSTATE 23505), including violations wrapped with %w.
func IsUniqueErr(err error) bool {
	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		return pgErr.Code == uniqueViolationCode
	}

	return false
}
