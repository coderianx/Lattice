package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/coderianx/Lattice/backend/internal/models"
	"github.com/coderianx/Lattice/backend/internal/repository"
)

func RegisterHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	var req models.RegisterReq

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_request",
		})

		return
	}

	normalizeRegisterReq(&req)

	if err := validateRegisterReq(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": err.Error(),
		})

		return
	}

	hashedPassword, err := hashPassword(req.Password)

	if err != nil {
		w.WriteHeader(500)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	err = repository.InsertNewUser(
		r.Context(),
		req.Name,
		req.Username,
		hashedPassword,
	)

	if err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) {
			w.WriteHeader(409)

			json.NewEncoder(w).Encode(map[string]any{
				"error": "username_already_taken",
			})

			return
		}

		w.WriteHeader(500)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	w.WriteHeader(201)

	json.NewEncoder(w).Encode(map[string]any{
		"error": "user_registered",
	})
}

func LoginHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	var req models.LoginReq

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_request",
		})

		return
	}

	normalizeLoginReq(&req)

	if err := validateLoginReq(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": err.Error(),
		})

		return
	}

	user, err := repository.GetUserWithUsername(
		r.Context(),
		req.Username,
	)

	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			w.WriteHeader(401)

			json.NewEncoder(w).Encode(map[string]any{
				"error": "invalid_credentials",
			})

			return
		}

		w.WriteHeader(500)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	if !verifyPassword(user.PasswordDB, req.Password) {
		w.WriteHeader(401)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_credentials",
		})

		return
	}

	token, err := generateJwtToken(
		user.UserID,
		user.Username,
	)

	if err != nil {
		w.WriteHeader(500)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	refreshToken, err := generateRefreshToken()

	if err != nil {
		w.WriteHeader(500)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	err = repository.InsertRefreshToken(
		r.Context(),
		user.UserID,
		hashRefreshToken(refreshToken),
		time.Now().Add(refreshTokenTTL),
	)

	if err != nil {
		w.WriteHeader(500)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	w.WriteHeader(200)

	json.NewEncoder(w).Encode(map[string]any{
		"token":         token,
		"refresh_token": refreshToken,
	})
}

func RefreshHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	var req models.RefreshReq

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_request",
		})

		return
	}

	userID, username, expiresAt, err := repository.ConsumeRefreshToken(
		r.Context(),
		hashRefreshToken(req.RefreshToken),
	)

	if err != nil {
		if errors.Is(err, repository.ErrRefreshTokenNotFound) {
			w.WriteHeader(401)

			json.NewEncoder(w).Encode(map[string]any{
				"error": "invalid_refresh_token",
			})

			return
		}

		w.WriteHeader(500)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	if time.Now().After(expiresAt) {
		w.WriteHeader(401)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "invalid_refresh_token",
		})

		return
	}

	token, err := generateJwtToken(userID, username)

	if err != nil {
		w.WriteHeader(500)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	refreshToken, err := generateRefreshToken()

	if err != nil {
		w.WriteHeader(500)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	err = repository.InsertRefreshToken(
		r.Context(),
		userID,
		hashRefreshToken(refreshToken),
		time.Now().Add(refreshTokenTTL),
	)

	if err != nil {
		w.WriteHeader(500)

		json.NewEncoder(w).Encode(map[string]any{
			"error": "internal_error",
		})

		return
	}

	w.WriteHeader(200)

	json.NewEncoder(w).Encode(map[string]any{
		"token":         token,
		"refresh_token": refreshToken,
	})
}
