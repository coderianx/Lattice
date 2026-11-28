// Package store owns the database: the process-wide connection pool,
// schema bootstrap, and helpers for interpreting PostgreSQL errors.
package store

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DB is the process-wide connection pool. It stays nil until
// ConnectDatabase succeeds; every repository call assumes it is ready.
var DB *pgxpool.Pool

// ConnectDatabase builds the pool from the DB_URL environment variable.
// It returns an error when DB_URL is unset or malformed. It does not
// contact the server, so an unreachable database surfaces on first query.
func ConnectDatabase() error {
	var err error

	DB_URL := os.Getenv("DB_URL")

	if len(DB_URL) == 0 {
		return errors.New("store: DB_URL is not set in .env")
	}

	DB, err = pgxpool.New(
		context.Background(),
		DB_URL,
	)

	if err != nil {
		return err
	}

	return nil
}

// CreateTables creates the users, refresh_tokens, posts, post_likes and
// comments tables when they do not exist yet. It must run after
// ConnectDatabase.
func CreateTables() error {

	_, err := DB.Exec(
		context.Background(),
		`
		CREATE TABLE IF NOT EXISTS users(
            id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			name TEXT NOT NULL,
            username TEXT NOT NULL UNIQUE,
            password TEXT NOT NULL,
            avatar_url TEXT,
            avatar_file_id TEXT,
            created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
        );
		`,
	)

	if err != nil {
		return fmt.Errorf("store: create 'users' table error: %w", err)
	}

	_, err = DB.Exec(
		context.Background(),
		`
		CREATE TABLE IF NOT EXISTS refresh_tokens(
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			token_hash CHAR(64) NOT NULL UNIQUE,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		`,
	)

	if err != nil {
		return fmt.Errorf("store: create 'refresh_tokens' table error: %w", err)
	}

	_, err = DB.Exec(
		context.Background(),
		`
		CREATE TABLE IF NOT EXISTS posts(
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			content TEXT NOT NULL,
			tags TEXT[],
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		`,
	)

	if err != nil {
		return fmt.Errorf("store: create 'posts' table error: %w", err)
	}

	_, err = DB.Exec(
		context.Background(),
		`
		CREATE TABLE IF NOT EXISTS post_likes (
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			post_id BIGINT NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
			user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

			UNIQUE(user_id, post_id)
		);
		`,
	)

	if err != nil {
		return fmt.Errorf("store: create 'post_likes' table error: %w", err)
	}

	// parent_comment_id uses ON DELETE SET NULL on purpose: deleting a
	// comment must not destroy other users' replies, so they survive as
	// top-level comments instead -- the closest simple match to how
	// Twitter keeps replies of a deleted reply.
	_, err = DB.Exec(
		context.Background(),
		`
		CREATE TABLE IF NOT EXISTS comments(
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			post_id BIGINT NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
			user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			parent_comment_id BIGINT REFERENCES comments(id) ON DELETE SET NULL,
			content TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		`,
	)

	if err != nil {
		return fmt.Errorf("store: create 'comments' table error: %w", err)
	}

	// The comment list of a post is its most common read, so the post
	// scope gets an index of its own.
	_, err = DB.Exec(
		context.Background(),
		`
		CREATE INDEX IF NOT EXISTS idx_comments_post_id ON comments(post_id);
		`,
	)

	if err != nil {
		return fmt.Errorf("store: create 'comments' post_id index error: %w", err)
	}

	return nil
}
