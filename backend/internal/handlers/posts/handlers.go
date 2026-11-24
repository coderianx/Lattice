// Package posts implements the post endpoints of the Lattice API.
package posts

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

// CreateNewPostHandler decodes and validates the JSON body of a post
// creation request for the authenticated user. It answers 401 without a
// valid token and 400 for malformed JSON or invalid fields. The post is
// not persisted yet: valid requests fall through with an empty 200 until
// InsertNewPost lands.
func CreateNewPostHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	// The claims are not needed until the post is stored; the check only
	// fails closed if the handler is ever mounted unprotected.
	_, ok := middlewares.ClaimsFromContext(r.Context())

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
