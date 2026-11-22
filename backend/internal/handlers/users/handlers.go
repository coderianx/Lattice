// Package users implements the user endpoints of the Lattice API: the
// authenticated user's own profile, lookup of other users by username,
// and avatar uploads backed by ImageKit.
package users

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/coderianx/Lattice/backend/internal/media"
	"github.com/coderianx/Lattice/backend/internal/middlewares"
	"github.com/coderianx/Lattice/backend/internal/repository"
	"github.com/go-chi/chi/v5"
)

const (
	maxAvatarBytes int64 = 5 << 20 // 5 MB

	avatarFileField = "avatar"
)

// UploadProfileHandler stores the multipart "avatar" field of the
// authenticated user in ImageKit and records the resulting URL on the
// user row, deleting the avatar it replaces. It answers 200 with the new
// avatar_url, 400 for a missing, oversized, or non-image file, 401 without
// a valid token, and 500 on internal failure.
func UploadProfileHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	claims, ok := middlewares.ClaimsFromContext(r.Context())

	if !ok {
		w.WriteHeader(401)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_token",
		})

		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxAvatarBytes)

	file, header, err := r.FormFile(avatarFileField)

	if err != nil {
		writeUploadError(w, err)

		return
	}

	defer file.Close()

	data, err := io.ReadAll(file)

	if err != nil {
		writeUploadError(w, err)

		return
	}

	if !isAllowedImage(data) {
		w.WriteHeader(400)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "unsupported_media_type",
		})

		return
	}

	kit, err := media.NewImageKit()

	if err != nil {
		w.WriteHeader(500)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	fileName := filepath.Base(header.Filename)

	if len(fileName) == 0 {
		fileName = "avatar"
	}

	result, err := kit.UploadAvatar(
		r.Context(),
		fileName,
		data,
	)

	if err != nil {
		w.WriteHeader(500)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	oldFileID, err := repository.UpdateUserAvatar(
		r.Context(),
		claims.UserID,
		result.URL,
		result.FileID,
	)

	if err != nil {
		// The file already landed in ImageKit; remove it so a failed DB
		// write does not leave orphaned media behind.
		_ = kit.DeleteFile(context.Background(), result.FileID)

		w.WriteHeader(500)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	// Best-effort cleanup of the avatar the upload replaced.
	if len(oldFileID) > 0 {
		_ = kit.DeleteFile(context.Background(), oldFileID)
	}

	w.WriteHeader(200)

	json.NewEncoder(w).Encode(map[string]any{
		"error":      "avatar_updated",
		"avatar_url": result.URL,
	})
}

// GetMeHandler returns the public profile of the authenticated user. A
// still-valid token whose account no longer exists answers 404.
func GetMeHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	claims, ok := middlewares.ClaimsFromContext(r.Context())

	if !ok {
		w.WriteHeader(401)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_token",
		})

		return
	}

	profile, err := repository.GetUserWithID(
		r.Context(),
		claims.UserID,
	)

	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			w.WriteHeader(404)

			json.NewEncoder(w).Encode(map[string]any{
				"error": "user_not_found",
			})

			return
		}

		w.WriteHeader(500)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	w.WriteHeader(200)

	json.NewEncoder(w).Encode(map[string]any{
		"id":         profile.UserID,
		"name":       profile.Name,
		"username":   profile.Username,
		"avatar_url": profile.AvatarURL,
		"created_at": profile.CreatedAt,
	})
}

// GetUserHandler returns the public profile of the user named in the
// {username} URL parameter. A username that cannot be valid answers 400;
// an unknown one answers 404.
func GetUserHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	// The route lives behind the Auth middleware; the claims check only
	// fails closed if the handler is ever mounted unprotected.
	_, ok := middlewares.ClaimsFromContext(r.Context())

	if !ok {
		w.WriteHeader(401)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_token",
		})

		return
	}

	username := strings.TrimSpace(chi.URLParam(r, "username"))

	if len(username) < 3 || len(username) > 32 {
		w.WriteHeader(400)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_username",
		})

		return
	}

	profile, err := repository.GetUserProfileWithUsername(
		r.Context(),
		username,
	)

	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			w.WriteHeader(404)

			json.NewEncoder(w).Encode(map[string]any{
				"error": "user_not_found",
			})

			return
		}

		w.WriteHeader(500)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	w.WriteHeader(200)

	json.NewEncoder(w).Encode(map[string]any{
		"id":         profile.UserID,
		"name":       profile.Name,
		"username":   profile.Username,
		"avatar_url": profile.AvatarURL,
		"created_at": profile.CreatedAt,
	})
}

func writeUploadError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(400)

	var maxBytesErr *http.MaxBytesError

	if errors.As(err, &maxBytesErr) {
		json.NewEncoder(w).Encode(map[string]any{
			"error": "file_too_large",
		})

		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"error": "invalid_file",
	})
}

func isAllowedImage(data []byte) bool {
	sniff := data

	if len(sniff) > 512 {
		sniff = sniff[:512]
	}

	switch http.DetectContentType(sniff) {
	case "image/jpeg", "image/png":
		return true
	}

	return isWebp(sniff)
}

// isWebp reports whether data starts with the 12-byte RIFF/WEBP signature.
// http.DetectContentType does not recognize WebP, so avatar uploads sniff
// the container header manually.
func isWebp(data []byte) bool {
	return len(data) >= 12 &&
		string(data[:4]) == "RIFF" &&
		string(data[8:12]) == "WEBP"
}
