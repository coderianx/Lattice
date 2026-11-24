package repository

import (
	"context"
	"errors"

	"github.com/coderianx/Lattice/backend/internal/store"
)

// ErrPostNotFound is returned by DeletePost when the post does not exist
// or does not belong to the caller -- deliberately the same error, so
// responses do not leak which posts exist.
var ErrPostNotFound = errors.New("repository: post not found")

// DeletePost deletes the post with the given id when it belongs to the
// given user. It returns ErrPostNotFound when the post is unknown or
// owned by someone else; ownership is enforced in the WHERE clause, not
// checked afterwards.
func DeletePost(
	ctx context.Context,
	postID int64,
	userID int64,
) error {
	tag, err := store.DB.Exec(
		ctx,
		`
		DELETE FROM posts
		WHERE id = $1 AND user_id = $2
		`,
		postID,
		userID,
	)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrPostNotFound
	}

	return nil
}
