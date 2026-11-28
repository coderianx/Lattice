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
	// LikeCount is the number of likes the post has received. The read
	// queries carry it along as a subquery column instead of a separate
	// lookup, so listing posts costs no extra round trips.
	LikeCount int64
	// CommentCount is the number of comments the post has received,
	// replies included. Like LikeCount it is carried as a subquery
	// column so listing posts costs no extra round trips.
	CommentCount int64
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
		SELECT p.id, p.user_id, p.content, p.tags, p.created_at, u.username,
			(SELECT COUNT(*) FROM post_likes pl WHERE pl.post_id = p.id) AS like_count,
			(SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id) AS comment_count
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

		if err := rows.Scan(&post.PostID, &post.UserID, &post.Content, &post.Tags, &post.CreatedAt, &post.Username, &post.LikeCount, &post.CommentCount); err != nil {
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
		SELECT p.id, p.user_id, p.content, p.tags, p.created_at, u.username,
			(SELECT COUNT(*) FROM post_likes pl WHERE pl.post_id = p.id) AS like_count,
			(SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id) AS comment_count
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

		if err := rows.Scan(&post.PostID, &post.UserID, &post.Content, &post.Tags, &post.CreatedAt, &post.Username, &post.LikeCount, &post.CommentCount); err != nil {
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
		SELECT p.id, p.user_id, p.content, p.tags, p.created_at, u.username,
			(SELECT COUNT(*) FROM post_likes pl WHERE pl.post_id = p.id) AS like_count,
			(SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id) AS comment_count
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
		&post.LikeCount,
		&post.CommentCount,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Post{}, ErrPostNotFound
		}

		return Post{}, err
	}

	return post, nil
}

// ErrPostAlreadyLiked is returned by LikePost when the user already has a
// stored like on the post, so a repeated like is reported instead of
// silently succeeding.
var ErrPostAlreadyLiked = errors.New("repository: post already liked")

// LikePost stores the given user's like on the given post. It answers
// ErrPostNotFound when the post does not exist and ErrPostAlreadyLiked
// when the like is already stored; the existence check runs first so an
// unknown post is never mistaken for a duplicate like, mirroring how
// UnlikePost separates its two errors.
func LikePost(
	ctx context.Context,
	postID int64,
	userID int64,
) error {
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
		return err
	}

	if !postIsExists {
		return ErrPostNotFound
	}

	_, err = store.DB.Exec(
		ctx,
		`
		INSERT INTO post_likes (
			post_id, user_id
		)
		VALUES ($1,$2)
		`,
		postID,
		userID,
	)

	if err != nil {
		if store.IsUniqueErr(err) {
			return ErrPostAlreadyLiked
		}

		return err
	}

	return nil
}

// ErrPostNotLiked is returned by UnlikePost when the user has not
// liked the post, so a repeated unlike is reported instead of
// silently succeeding.
var ErrPostNotLiked = errors.New("repository: post not liked")

// UnlikePost removes the given user's like from the given post. The
// post's existence is checked first so an unknown post answers
// ErrPostNotFound, while a like that was never stored answers
// ErrPostNotLiked.
func UnlikePost(
	ctx context.Context,
	postID int64,
	userID int64,
) error {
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
		return err
	}

	if !postIsExists {
		return ErrPostNotFound
	}

	tag, err := store.DB.Exec(
		ctx,
		`
		DELETE FROM post_likes
		WHERE post_id = $1 AND user_id = $2
		`,
		postID,
		userID,
	)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrPostNotLiked
	}

	return nil
}

// StatusPostLike reports whether the given user has a stored like on
// the given post. The post's existence and the like state are resolved
// in one query; an unknown post answers ErrPostNotFound so callers can
// distinguish it from a post that is simply not liked.
func StatusPostLike(
	ctx context.Context,
	postID int64,
	userID int64,
) (bool, error) {
	var postIsExists, postIsLiked bool

	err := store.DB.QueryRow(
		ctx,
		`
		SELECT
			EXISTS (
				SELECT 1
				FROM posts
				WHERE id = $1
			),
			EXISTS (
				SELECT 1
				FROM post_likes
				WHERE post_id = $1 AND user_id = $2
			);
		`,
		postID,
		userID,
	).Scan(
		&postIsExists,
		&postIsLiked,
	)

	if err != nil {
		return false, fmt.Errorf("repository: check post like status: %w", err)
	}

	if !postIsExists {
		return false, ErrPostNotFound
	}

	return postIsLiked, nil
}
