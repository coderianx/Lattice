package repository

import (
	"context"
	"errors"
	"time"

	"github.com/coderianx/Lattice/backend/internal/store"
	"github.com/jackc/pgx/v5"
)

// UpdateUserAvatar stores a new avatar on the user row and returns the
// ImageKit file id it replaced, or an empty string when the user had no
// avatar before.
func UpdateUserAvatar(
	ctx context.Context,
	userID int64,
	avatarURL string,
	avatarFileID string,
) (string, error) {
	var oldFileID *string

	err := store.DB.QueryRow(
		ctx,
		`
		WITH old AS (
			SELECT avatar_file_id FROM users WHERE id = $1
		)
		UPDATE users u
		SET avatar_url = $2, avatar_file_id = $3
		FROM old
		WHERE u.id = $1
		RETURNING old.avatar_file_id
		`,
		userID,
		avatarURL,
		avatarFileID,
	).Scan(&oldFileID)

	if err != nil {
		return "", err
	}

	if oldFileID == nil {
		return "", nil
	}

	return *oldFileID, nil
}

// UserProfile is the public profile of a user: everything safe to expose
// to clients, so no password hash and no ImageKit file id.
type UserProfile struct {
	// UserID is the database id of the account.
	UserID int64
	// Name is the display name of the account.
	Name string
	// Username is the login name of the account.
	Username string
	// AvatarURL is the public delivery URL of the account's avatar; it is
	// empty when the account has none.
	AvatarURL string
	// CreatedAt is the time the account was registered.
	CreatedAt time.Time
}

// GetUserWithID fetches the public profile of the account with the given
// id. It returns ErrUserNotFound when the id is unknown.
func GetUserWithID(
	ctx context.Context,
	userID int64,
) (UserProfile, error) {
	var profile UserProfile

	var avatarURL *string

	err := store.DB.QueryRow(
		ctx,
		`
		SELECT id, name, username, avatar_url, created_at
		FROM users
		WHERE id = $1
		`,
		userID,
	).Scan(
		&profile.UserID,
		&profile.Name,
		&profile.Username,
		&avatarURL,
		&profile.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return UserProfile{}, ErrUserNotFound
		}

		return UserProfile{}, err
	}

	if avatarURL != nil {
		profile.AvatarURL = *avatarURL
	}

	return profile, nil
}

// GetUserProfileWithUsername fetches the public profile of a user by
// username. Unlike the auth flow's GetUserWithUsername it never touches
// the password hash.
func GetUserProfileWithUsername(
	ctx context.Context,
	username string,
) (UserProfile, error) {
	var profile UserProfile

	var avatarURL *string

	err := store.DB.QueryRow(
		ctx,
		`
		SELECT id, name, username, avatar_url, created_at
		FROM users
		WHERE username = $1
		`,
		username,
	).Scan(
		&profile.UserID,
		&profile.Name,
		&profile.Username,
		&avatarURL,
		&profile.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return UserProfile{}, ErrUserNotFound
		}

		return UserProfile{}, err
	}

	if avatarURL != nil {
		profile.AvatarURL = *avatarURL
	}

	return profile, nil
}
