package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/coderianx/Lattice/backend/internal/store"
)

// Comment is a stored comment of a post, together with the identity of
// its author and the comment it replies to.
type Comment struct {
	// CommentID is the database id of the comment.
	CommentID int64
	// PostID is the database id of the commented post.
	PostID int64
	// UserID is the database id of the author.
	UserID int64
	// Username is the login name of the author.
	Username string
	// ParentCommentID is the id of the comment this one replies to. It
	// is nil for a top-level comment; deleting the parent clears it and
	// the reply survives as a new top-level comment.
	ParentCommentID *int64
	// Content is the text body of the comment.
	Content string
	// CreatedAt is the time the comment was stored.
	CreatedAt time.Time
}

// ErrParentCommentInvalid is returned by InsertNewComment when the
// parent comment does not exist, belongs to another post, or is itself
// a reply. All three cases are deliberately the same error: the client
// needs the same answer either way, and the response never reveals
// which comments exist.
var ErrParentCommentInvalid = errors.New("repository: parent comment invalid")

// InsertNewComment stores a new comment on the given post for the given
// user with an already normalized and validated content. The parent
// comment, when given, must belong to the same post and must not be a
// reply itself -- one level of nesting is the maximum. The post and the
// parent are resolved in a single round trip before the insert.
func InsertNewComment(
	ctx context.Context,
	postID int64,
	userID int64,
	content string,
	parentCommentID *int64,
) error {
	var postIsExists, parentIsValid bool

	err := store.DB.QueryRow(
		ctx,
		`
		SELECT
			EXISTS (
				SELECT 1
				FROM posts
				WHERE id = $1
			),
			CASE
				WHEN $2::BIGINT IS NULL THEN TRUE
				ELSE EXISTS (
					SELECT 1
					FROM comments
					WHERE id = $2 AND post_id = $1 AND parent_comment_id IS NULL
				)
			END;
		`,
		postID,
		parentCommentID,
	).Scan(
		&postIsExists,
		&parentIsValid,
	)

	if err != nil {
		return fmt.Errorf("repository: check comment target: %w", err)
	}

	if !postIsExists {
		return ErrPostNotFound
	}

	if !parentIsValid {
		return ErrParentCommentInvalid
	}

	_, err = store.DB.Exec(
		ctx,
		`
		INSERT INTO comments (
			post_id, user_id, parent_comment_id, content
		)
		VALUES ($1,$2,$3,$4)
		`,
		postID,
		userID,
		parentCommentID,
		content,
	)

	if err != nil {
		return fmt.Errorf("repository: insert comments table: %w", err)
	}

	return nil
}

// ListCommentsByPostID returns the comments of the given post, newest
// first, paginated by limit and offset. The join with users brings the
// author identity along. Replies share the same flat, time-ordered list
// as the top-level comments; ParentCommentID lets the caller group them
// under their parent.
func ListCommentsByPostID(
	ctx context.Context,
	postID int64,
	limit int,
	offset int,
) ([]Comment, error) {
	var postIsExists bool

	err := store.DB.QueryRow(
		ctx,
		`
		SELECT EXISTS (
			SELECT 1
			FROM posts
			WHERE id = $1
		);
		`,
		postID,
	).Scan(
		&postIsExists,
	)

	if err != nil {
		return nil, fmt.Errorf("repository: check post existence: %w", err)
	}

	if !postIsExists {
		return nil, ErrPostNotFound
	}

	rows, err := store.DB.Query(
		ctx,
		`
		SELECT c.id, c.post_id, c.user_id, u.username, c.parent_comment_id, c.content, c.created_at
		FROM comments c
		JOIN users u ON u.id = c.user_id
		WHERE c.post_id = $1
		ORDER BY c.created_at DESC, c.id DESC
		LIMIT $2 OFFSET $3
		`,
		postID,
		limit,
		offset,
	)

	if err != nil {
		return nil, fmt.Errorf("repository: list comments: %w", err)
	}

	defer rows.Close()

	// Start with an empty slice so an empty result encodes as []
	// instead of null.
	comments := []Comment{}

	for rows.Next() {
		var comment Comment

		err = rows.Scan(
			&comment.CommentID,
			&comment.PostID,
			&comment.UserID,
			&comment.Username,
			&comment.ParentCommentID,
			&comment.Content,
			&comment.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("repository: scan comment: %w", err)
		}

		comments = append(comments, comment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: list comments: %w", err)
	}

	return comments, nil
}

// ErrCommentNotFound is returned by DeleteComment when the comment does
// not exist, belongs to another post, or does not belong to the caller
// -- deliberately the same error, so responses do not leak which
// comments exist.
var ErrCommentNotFound = errors.New("repository: comment not found")

// DeleteComment deletes the comment with the given id when it belongs to
// the given post and user. Ownership is enforced in the WHERE clause,
// not checked afterwards, so an unknown comment and someone else's
// comment are indistinguishable. The deleted comment's replies survive
// and become top-level comments.
func DeleteComment(
	ctx context.Context,
	postID int64,
	commentID int64,
	userID int64,
) error {
	tag, err := store.DB.Exec(
		ctx,
		`
		DELETE FROM comments
		WHERE id = $1 AND post_id = $2 AND user_id = $3
		`,
		commentID,
		postID,
		userID,
	)

	if err != nil {
		return fmt.Errorf("repository: delete comment: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrCommentNotFound
	}

	return nil
}
