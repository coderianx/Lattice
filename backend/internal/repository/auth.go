package repository

import (
	"context"
	"errors"
	"time"

	"github.com/coderianx/Lattice/backend/internal/store"
	"github.com/jackc/pgx/v5"
)

var ErrUserAlreadyExists = errors.New("repository: username already taken")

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

type User struct {
	UserID     int64
	Username   string
	PasswordDB string
}

var ErrUserNotFound = errors.New("repository: user not found")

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
