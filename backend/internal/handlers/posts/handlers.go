// Package posts implements the post endpoints of the Lattice API.
package posts

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/coderianx/Lattice/backend/internal/middlewares"
	"github.com/coderianx/Lattice/backend/internal/models"
	"github.com/coderianx/Lattice/backend/internal/repository"
	"github.com/go-chi/chi/v5"
)

// CreateNewPostHandler creates a new post from the JSON request body for
// the authenticated user. It answers 201 post_created, 401 without a
// valid token, and 400 for malformed JSON or invalid fields.
func CreateNewPostHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	claims, ok := middlewares.ClaimsFromContext(r.Context())

	if !ok {
		w.WriteHeader(http.StatusUnauthorized)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "unauthorized",
		})

		return
	}

	var req models.CreateNewPostReq

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_request",
		})

		return
	}

	normalizeCreateNewPostReq(&req)

	if err := validateCreateNewPostReq(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": err.Error(),
		})

		return
	}

	err = repository.InsertNewPost(
		r.Context(),
		claims.UserID,
		req.Content,
		req.Tags,
	)

	if err != nil {
		w.WriteHeader(500)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	w.WriteHeader(201)

	json.NewEncoder(w).Encode(map[string]any{
		"message": "post_created",
	})
}

// DeletePostHandler deletes the post named in the {id} URL parameter when
// it belongs to the authenticated user. It answers 401 without a valid
// token, 400 for a malformed id, 404 when the post is unknown or owned by
// someone else (the same answer on purpose), and 200 once the post is
// gone.
func DeletePostHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	claims, ok := middlewares.ClaimsFromContext(r.Context())

	if !ok {
		w.WriteHeader(http.StatusUnauthorized)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "unauthorized",
		})

		return
	}

	postID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	if err != nil || postID <= 0 {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_post_id",
		})

		return
	}

	err = repository.DeletePost(
		r.Context(),
		postID,
		claims.UserID,
	)

	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			w.WriteHeader(http.StatusNotFound)

			json.NewEncoder(w).Encode(map[string]any{
				"error": "post_not_found",
			})

			return
		}

		w.WriteHeader(http.StatusInternalServerError)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]any{
		"error": "post_deleted",
	})
}

// ListMyPostsHandler returns the authenticated user's own posts, newest
// first. It answers 401 without a valid token, 400 for malformed limit or
// offset query parameters, and 200 with a possibly empty "posts" array.
// Pagination: limit (default 20, at most 50) and offset (default 0).
func ListMyPostsHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	claims, ok := middlewares.ClaimsFromContext(r.Context())

	if !ok {
		w.WriteHeader(http.StatusUnauthorized)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "unauthorized",
		})

		return
	}

	limit, offset, paginationErr := parsePostListPagination(r)

	if paginationErr != "" {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": paginationErr,
		})

		return
	}

	posts, err := repository.ListPostsByUserID(
		r.Context(),
		claims.UserID,
		limit,
		offset,
	)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	items := make([]map[string]any, 0, len(posts))

	for _, post := range posts {
		items = append(items, map[string]any{
			"id":            post.PostID,
			"user_id":       post.UserID,
			"username":      post.Username,
			"content":       post.Content,
			"tags":          post.Tags,
			"created_at":    post.CreatedAt,
			"like_count":    post.LikeCount,
			"comment_count": post.CommentCount,
		})
	}

	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]any{
		"posts": items,
	})
}

// parsePostListPagination reads the limit and offset query parameters.
// It returns the effective values and an error code, empty when both are
// valid: limit defaults to 20 and is capped at 1..50, offset defaults to
// 0 and must not be negative.
func parsePostListPagination(r *http.Request) (int, int, string) {
	limit := defaultPostListLimit

	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)

		if err != nil || parsed < minPostListLimit || parsed > maxPostListLimit {
			return 0, 0, "invalid_limit"
		}

		limit = parsed
	}

	offset := 0

	if raw := r.URL.Query().Get("offset"); raw != "" {
		parsed, err := strconv.Atoi(raw)

		if err != nil || parsed < 0 {
			return 0, 0, "invalid_offset"
		}

		offset = parsed
	}

	return limit, offset, ""
}

// LatestPostsHandler returns the 50 most recent posts across all users,
// newest first. It answers 401 without a valid token and 200 with a
// possibly empty "posts" array. The limit is fixed; the handler takes no
// pagination parameters.
func LatestPostsHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	// The route lives behind the Auth middleware; the claims check only
	// fails closed if the handler is ever mounted unprotected.
	_, ok := middlewares.ClaimsFromContext(r.Context())

	if !ok {
		w.WriteHeader(http.StatusUnauthorized)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "unauthorized",
		})

		return
	}

	posts, err := repository.ListLatestPosts(
		r.Context(),
		latestPostsLimit,
	)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	items := make([]map[string]any, 0, len(posts))

	for _, post := range posts {
		items = append(items, map[string]any{
			"id":            post.PostID,
			"user_id":       post.UserID,
			"username":      post.Username,
			"content":       post.Content,
			"tags":          post.Tags,
			"created_at":    post.CreatedAt,
			"like_count":    post.LikeCount,
			"comment_count": post.CommentCount,
		})
	}

	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]any{
		"posts": items,
	})
}

// ListPostsByUsernameHandler returns the posts of the user named in the
// {username} URL parameter, newest first. It answers 401 without a valid
// token, 400 for a username that cannot be valid or malformed limit and
// offset query parameters, 404 for an unknown user, and 200 with a
// possibly empty "posts" array. Pagination matches ListMyPostsHandler.
func ListPostsByUsernameHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	// The route lives behind the Auth middleware; the claims check only
	// fails closed if the handler is ever mounted unprotected.
	_, ok := middlewares.ClaimsFromContext(r.Context())

	if !ok {
		w.WriteHeader(http.StatusUnauthorized)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "unauthorized",
		})

		return
	}

	username := strings.TrimSpace(chi.URLParam(r, "username"))

	if len(username) < 3 || len(username) > 32 {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_username",
		})

		return
	}

	limit, offset, paginationErr := parsePostListPagination(r)

	if paginationErr != "" {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": paginationErr,
		})

		return
	}

	profile, err := repository.GetUserProfileWithUsername(
		r.Context(),
		username,
	)

	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			w.WriteHeader(http.StatusNotFound)

			json.NewEncoder(w).Encode(map[string]any{
				"error": "user_not_found",
			})

			return
		}

		w.WriteHeader(http.StatusInternalServerError)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	posts, err := repository.ListPostsByUserID(
		r.Context(),
		profile.UserID,
		limit,
		offset,
	)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	items := make([]map[string]any, 0, len(posts))

	for _, post := range posts {
		items = append(items, map[string]any{
			"id":            post.PostID,
			"user_id":       post.UserID,
			"username":      post.Username,
			"content":       post.Content,
			"tags":          post.Tags,
			"created_at":    post.CreatedAt,
			"like_count":    post.LikeCount,
			"comment_count": post.CommentCount,
		})
	}

	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]any{
		"posts": items,
	})
}

// GetPostByIdHandler returns a single post with its author identity,
// identified by the {id} URL parameter. It answers 401 without a valid
// token, 400 for a malformed id, 404 for an unknown post, and 200 with
// the post.
func GetPostByIdHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	// The route lives behind the Auth middleware; the claims check only
	// fails closed if the handler is ever mounted unprotected.
	_, ok := middlewares.ClaimsFromContext(r.Context())

	if !ok {
		w.WriteHeader(http.StatusUnauthorized)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "unauthorized",
		})

		return
	}

	postID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	if err != nil || postID <= 0 {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_post_id",
		})

		return
	}

	post, err := repository.GetPostByID(
		r.Context(),
		postID,
	)

	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			w.WriteHeader(http.StatusNotFound)

			json.NewEncoder(w).Encode(map[string]any{
				"error": "post_not_found",
			})

			return
		}

		w.WriteHeader(http.StatusInternalServerError)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]any{
		"id":            post.PostID,
		"user_id":       post.UserID,
		"username":      post.Username,
		"content":       post.Content,
		"tags":          post.Tags,
		"created_at":    post.CreatedAt,
		"like_count":    post.LikeCount,
		"comment_count": post.CommentCount,
	})
}

// LikePostHandler likes the post named in the {id} URL parameter for the
// authenticated user. It answers 401 without a valid token, 400 for a
// malformed id, 404 for an unknown post, 409 when the user has already
// liked the post, and 200 once the like is stored.
func LikePostHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	claims, ok := middlewares.ClaimsFromContext(r.Context())

	if !ok {
		w.WriteHeader(http.StatusUnauthorized)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "unauthorized",
		})

		return
	}

	postID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	if err != nil || postID <= 0 {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_post_id",
		})

		return
	}

	err = repository.LikePost(
		r.Context(),
		postID,
		claims.UserID,
	)

	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			w.WriteHeader(http.StatusNotFound)

			json.NewEncoder(w).Encode(map[string]any{
				"error": "post_not_found",
			})

			return
		}

		if errors.Is(err, repository.ErrPostAlreadyLiked) {
			w.WriteHeader(http.StatusConflict)

			json.NewEncoder(w).Encode(map[string]any{
				"error": "post_already_liked",
			})

			return
		}

		w.WriteHeader(http.StatusInternalServerError)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]any{
		"message": "post_liked",
	})
}

// UnlikePostHandler removes the authenticated user's like from the
// post named in the {id} URL parameter. It answers 401 without a
// valid token, 400 for a malformed id, 404 for an unknown post, 409
// when the user has not liked the post, and 200 once the like is
// removed.
func UnlikePostHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	claims, ok := middlewares.ClaimsFromContext(r.Context())

	if !ok {
		w.WriteHeader(http.StatusUnauthorized)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "unauthorized",
		})

		return
	}

	postID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	if err != nil || postID <= 0 {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_post_id",
		})

		return
	}

	err = repository.UnlikePost(
		r.Context(),
		postID,
		claims.UserID,
	)

	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			w.WriteHeader(http.StatusNotFound)

			json.NewEncoder(w).Encode(map[string]any{
				"error": "post_not_found",
			})

			return
		}

		if errors.Is(err, repository.ErrPostNotLiked) {
			w.WriteHeader(http.StatusConflict)

			json.NewEncoder(w).Encode(map[string]any{
				"error": "post_not_liked",
			})

			return
		}

		w.WriteHeader(http.StatusInternalServerError)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]any{
		"message": "post_unliked",
	})
}

// StatusPostLikeHandler reports whether the authenticated user has
// liked the post named in the {id} URL parameter. It answers 401
// without a valid token, 400 for a malformed id, 404 for an unknown
// post, and 200 with the like state otherwise.
func StatusPostLikeHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	claims, ok := middlewares.ClaimsFromContext(r.Context())

	if !ok {
		w.WriteHeader(http.StatusUnauthorized)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "unauthorized",
		})

		return
	}

	postID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	if err != nil || postID <= 0 {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_post_id",
		})

		return
	}

	liked, err := repository.StatusPostLike(
		r.Context(),
		postID,
		claims.UserID,
	)

	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			w.WriteHeader(http.StatusNotFound)

			json.NewEncoder(w).Encode(map[string]any{
				"error": "post_not_found",
			})

			return
		}

		w.WriteHeader(http.StatusInternalServerError)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]any{
		"liked": liked,
	})
}
