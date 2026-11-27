package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/coderianx/Lattice/backend/internal/store"
	"github.com/jackc/pgx/v5"
)

// InsertNewPost stores a new post for the given user with an already
// normalized and validated content and tag list.
func InsertNewPost(
	ctx context.Context,
	user_id int64,
	content string,
	tags []string,
) error {
	_, err := store.DB.Exec(
		ctx,
		`
		INSERT INTO posts (
			user_id, content, tags
		)
		VALUES ($1,$2,$3)
		`,
		user_id, content, tags,
	)

	if err != nil {
		return fmt.Errorf("repository: insert posts table: %w", err)
	}

	return nil
}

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

// Post is a stored post of an account, together with the identity of its
// author.
type Post struct {
	// PostID is the database id of the post.
	PostID int64
	// UserID is the database id of the author.
	UserID int64
	// Username is the login name of the author.
	Username string
	// Content is the text body of the post.
	Content string
	// Tags are the labels attached to the post.
	Tags []string
	// CreatedAt is the time the post was stored.
	CreatedAt time.Time
}

// ListPostsByUserID returns the posts of the given user, newest first,
// paginated by limit and offset. The join with users brings the author
// identity along.
func ListPostsByUserID(
	ctx context.Context,
	userID int64,
	limit int,
	offset int,
) ([]Post, error) {
	rows, err := store.DB.Query(
		ctx,
		`
		SELECT p.id, p.user_id, p.content, p.tags, p.created_at, u.username
		FROM posts p
		JOIN users u ON u.id = p.user_id
		WHERE p.user_id = $1
		ORDER BY p.created_at DESC, p.id DESC
		LIMIT $2 OFFSET $3
		`,
		userID,
		limit,
		offset,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	posts := make([]Post, 0)

	for rows.Next() {
		var post Post

		if err := rows.Scan(&post.PostID, &post.UserID, &post.Content, &post.Tags, &post.CreatedAt, &post.Username); err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}

// ListLatestPosts returns the given number of most recent posts across
// all users, newest first. The join with users brings the author
// identity along.
func ListLatestPosts(
	ctx context.Context,
	limit int,
) ([]Post, error) {
	rows, err := store.DB.Query(
		ctx,
		`
		SELECT p.id, p.user_id, p.content, p.tags, p.created_at, u.username
		FROM posts p
		JOIN users u ON u.id = p.user_id
		ORDER BY p.created_at DESC, p.id DESC
		LIMIT $1
		`,
		limit,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	posts := make([]Post, 0)

	for rows.Next() {
		var post Post

		if err := rows.Scan(&post.PostID, &post.UserID, &post.Content, &post.Tags, &post.CreatedAt, &post.Username); err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}

// GetPostByID fetches a single post by id, with the author identity.
// It returns ErrPostNotFound when no post has that id.
func GetPostByID(
	ctx context.Context,
	postID int64,
) (Post, error) {
	var post Post

	err := store.DB.QueryRow(
		ctx,
		`
		SELECT p.id, p.user_id, p.content, p.tags, p.created_at, u.username
		FROM posts p
		JOIN users u ON u.id = p.user_id
		WHERE p.id = $1
		`,
		postID,
	).Scan(
		&post.PostID,
		&post.UserID,
		&post.Content,
		&post.Tags,
		&post.CreatedAt,
		&post.Username,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Post{}, ErrPostNotFound
		}

		return Post{}, err
	}

	return post, nil
}
