// Package repository is the database access layer of Lattice: every SQL
// statement lives here, behind small functions that report failures as
// sentinel errors.
package repository

import (
	"context"
	"errors"
	"time"

	"github.com/coderianx/Lattice/backend/internal/store"
	"github.com/jackc/pgx/v5"
)

// ErrUserAlreadyExists is returned by InsertNewUser when the username is
// already taken.
var ErrUserAlreadyExists = errors.New("repository: username already taken")

// InsertNewUser stores a new account with an already-hashed password. It
// returns ErrUserAlreadyExists when the username collides with an
// existing account.
func InsertNewUser(
	ctx context.Context,
	name string,
	username string,
	password string,
) error {
	_, err := store.DB.Exec(
		ctx,
		`
		INSERT INTO users(name,username,password)
		VALUES ($1,$2,$3)
		`,
		name,
		username,
		password,
	)

	if err != nil {
		if store.IsUniqueErr(err) {
			return ErrUserAlreadyExists
		}

		return err
	}

	return nil
}

// User is the credential record of an account, used by the login flow
// only.
type User struct {
	// UserID is the database id of the account.
	UserID int64
	// Username is the login name of the account.
	Username string
	// PasswordDB is the stored bcrypt hash; it is never a plain-text
	// password.
	PasswordDB string
}

// ErrUserNotFound is returned when no account matches the lookup.
var ErrUserNotFound = errors.New("repository: user not found")

// GetUserWithUsername fetches the credential record of the account with
// the given username. It returns ErrUserNotFound when the username is
// unknown. The password hash travels here on purpose: this function is
// the login path.
func GetUserWithUsername(
	ctx context.Context,
	username string,
) (User, error) {

	var user User

	err := store.DB.QueryRow(
		ctx,
		`
		SELECT id, username, password
		FROM users
		WHERE username = $1
		`,
		username,
	).Scan(
		&user.UserID,
		&user.Username,
		&user.PasswordDB,
	)

	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return user, ErrUserNotFound
		}

		return user, err
	}

	return user, err
}

// InsertRefreshToken stores the SHA-256 hash of a refresh token with the
// given owner and expiry.
func InsertRefreshToken(
	ctx context.Context,
	userID int64,
	tokenHash string,
	expiresAt time.Time,
) error {
	_, err := store.DB.Exec(
		ctx,
		`
		INSERT INTO refresh_tokens(user_id,token_hash,expires_at)
		VALUES ($1,$2,$3)
		`,
		userID,
		tokenHash,
		expiresAt,
	)

	if err != nil {
		return err
	}

	return nil
}

// ErrRefreshTokenNotFound is returned by ConsumeRefreshToken when the
// token is unknown, already consumed, or belongs to a deleted account.
var ErrRefreshTokenNotFound = errors.New("repository: refresh token not found")

// ConsumeRefreshToken atomically deletes the given refresh token row and
// returns its owner. A single-use lookup keeps concurrent refresh attempts
// with the same token from rotating twice.
func ConsumeRefreshToken(
	ctx context.Context,
	tokenHash string,
) (int64, string, time.Time, error) {
	var userID int64
	var username string
	var expiresAt time.Time

	err := store.DB.QueryRow(
		ctx,
		`
		WITH deleted AS (
			DELETE FROM refresh_tokens
			WHERE token_hash = $1
			RETURNING user_id, expires_at
		)
		SELECT u.id, u.username, d.expires_at
		FROM users u
		JOIN deleted d ON d.user_id = u.id
		`,
		tokenHash,
	).Scan(&userID, &username, &expiresAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, "", time.Time{}, ErrRefreshTokenNotFound
		}

		return 0, "", time.Time{}, err
	}

	return userID, username, expiresAt, nil
}
