// Package comments implements the comment endpoints of the Lattice
// API. The routes live nested under the posts group as
// /api/v1/posts/{id}/comments and share its Auth middleware.
package comments

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/coderianx/Lattice/backend/internal/middlewares"
	"github.com/coderianx/Lattice/backend/internal/models"
	"github.com/coderianx/Lattice/backend/internal/repository"
	"github.com/go-chi/chi/v5"
)

// CreateNewCommentHandler stores a new comment, or a reply to an
// existing comment, on the post named in the {id} URL parameter for the
// authenticated user. It answers 201 comment_created, 401 without a
// valid token, 400 for malformed JSON, ids, content or parent comment,
// and 404 for an unknown post.
func CreateNewCommentHandler(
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

	var req models.CreateNewCommentReq

	err = json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_request",
		})

		return
	}

	normalizeCreateNewCommentReq(&req)

	if err := validateCreateNewCommentReq(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": err.Error(),
		})

		return
	}

	err = repository.InsertNewComment(
		r.Context(),
		postID,
		claims.UserID,
		req.Content,
		req.ParentCommentID,
	)

	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			w.WriteHeader(http.StatusNotFound)

			json.NewEncoder(w).Encode(map[string]any{
				"error": "post_not_found",
			})

			return
		}

		if errors.Is(err, repository.ErrParentCommentInvalid) {
			w.WriteHeader(http.StatusBadRequest)

			json.NewEncoder(w).Encode(map[string]any{
				"error": "invalid_parent_comment_id",
			})

			return
		}

		w.WriteHeader(http.StatusInternalServerError)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]any{
		"message": "comment_created",
	})
}

// ListPostCommentsHandler returns the comments of the post named in the
// {id} URL parameter, newest first, replies and top-level comments in
// one flat list. It answers 401 without a valid token, 400 for a
// malformed id or malformed limit and offset query parameters, 404 for
// an unknown post, and 200 with a possibly empty "comments" array.
// Pagination: limit (default 20, at most 50) and offset (default 0).
func ListPostCommentsHandler(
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

	limit, offset, paginationErr := parseCommentListPagination(r)

	if paginationErr != "" {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": paginationErr,
		})

		return
	}

	comments, err := repository.ListCommentsByPostID(
		r.Context(),
		postID,
		limit,
		offset,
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

	items := make([]map[string]any, 0, len(comments))

	for _, comment := range comments {
		items = append(items, map[string]any{
			"id":                comment.CommentID,
			"post_id":           comment.PostID,
			"user_id":           comment.UserID,
			"username":          comment.Username,
			"parent_comment_id": comment.ParentCommentID,
			"content":           comment.Content,
			"created_at":        comment.CreatedAt,
		})
	}

	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]any{
		"comments": items,
	})
}

// parseCommentListPagination reads the limit and offset query
// parameters. It returns the effective values and an error code, empty
// when both are valid: limit defaults to 20 and is capped at 1..50,
// offset defaults to 0 and must not be negative.
func parseCommentListPagination(r *http.Request) (int, int, string) {
	limit := defaultCommentListLimit

	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)

		if err != nil || parsed < minCommentListLimit || parsed > maxCommentListLimit {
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

// DeleteCommentHandler deletes the comment named in the {comment_id}
// URL parameter when it belongs to the post named in {id} and to the
// authenticated user. It answers 401 without a valid token, 400 for
// malformed ids, 404 when the comment is unknown or owned by someone
// else (the same answer on purpose), and 200 once the comment is gone.
// The deleted comment's replies survive and become top-level comments.
func DeleteCommentHandler(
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

	commentID, err := strconv.ParseInt(chi.URLParam(r, "comment_id"), 10, 64)

	if err != nil || commentID <= 0 {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_comment_id",
		})

		return
	}

	err = repository.DeleteComment(
		r.Context(),
		postID,
		commentID,
		claims.UserID,
	)

	if err != nil {
		if errors.Is(err, repository.ErrCommentNotFound) {
			w.WriteHeader(http.StatusNotFound)

			json.NewEncoder(w).Encode(map[string]any{
				"error": "comment_not_found",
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
		"message": "comment_deleted",
	})
}
