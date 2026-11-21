package models_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/coderianx/Lattice/backend/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The models package holds no logic; what it does hold is the wire contract.
// These tests pin the JSON field names so a tag rename cannot silently break
// the public API (e.g. a request field the handlers would read as empty).

func TestRegisterReq(t *testing.T) {
	t.Parallel()

	t.Run("marshals to the wire format", func(t *testing.T) {
		t.Parallel()

		payload, err := json.Marshal(models.RegisterReq{
			Name:     "Ada Lovelace",
			Username: "ada",
			Password: "correct horse",
		})

		require.NoError(t, err)
		assert.Equal(
			t,
			`{"name":"Ada Lovelace","username":"ada","password":"correct horse"}`,
			string(payload),
		)
	})

	t.Run("unmarshals from the wire format", func(t *testing.T) {
		t.Parallel()

		var got models.RegisterReq

		err := json.Unmarshal(
			[]byte(`{"name":"Ada Lovelace","username":"ada","password":"correct horse"}`),
			&got,
		)

		require.NoError(t, err)
		assert.Equal(t, models.RegisterReq{
			Name:     "Ada Lovelace",
			Username: "ada",
			Password: "correct horse",
		}, got)
	})
}

func TestLoginReq(t *testing.T) {
	t.Parallel()

	t.Run("marshals to the wire format", func(t *testing.T) {
		t.Parallel()

		payload, err := json.Marshal(models.LoginReq{
			Username: "ada",
			Password: "correct horse",
		})

		require.NoError(t, err)
		assert.Equal(t, `{"username":"ada","password":"correct horse"}`, string(payload))
	})

	t.Run("unmarshals from the wire format", func(t *testing.T) {
		t.Parallel()

		var got models.LoginReq

		err := json.Unmarshal([]byte(`{"username":"ada","password":"correct horse"}`), &got)

		require.NoError(t, err)
		assert.Equal(t, models.LoginReq{Username: "ada", Password: "correct horse"}, got)
	})
}

func TestRefreshReq(t *testing.T) {
	t.Parallel()

	t.Run("marshals to the wire format", func(t *testing.T) {
		t.Parallel()

		payload, err := json.Marshal(models.RefreshReq{RefreshToken: "tok"})

		require.NoError(t, err)
		assert.Equal(t, `{"refresh_token":"tok"}`, string(payload))
	})

	t.Run("unmarshals from the wire format", func(t *testing.T) {
		t.Parallel()

		var got models.RefreshReq

		err := json.Unmarshal([]byte(`{"refresh_token":"tok"}`), &got)

		require.NoError(t, err)
		assert.Equal(t, models.RefreshReq{RefreshToken: "tok"}, got)
	})

	t.Run("snake_case and camelCase keys are not interchangeable", func(t *testing.T) {
		t.Parallel()

		var got models.RefreshReq

		err := json.Unmarshal([]byte(`{"refreshToken":"tok"}`), &got)

		require.NoError(t, err)
		assert.Empty(t, got.RefreshToken, "camelCase key must not be accepted by accident")
	})
}

func TestClaims(t *testing.T) {
	t.Parallel()

	newClaims := func() models.Claims {
		return models.Claims{
			UserID:   42,
			Username: "ada",
			RegisteredClaims: jwt.RegisteredClaims{
				Issuer:    "lattice",
				ExpiresAt: jwt.NewNumericDate(time.Unix(2000, 0)),
				IssuedAt:  jwt.NewNumericDate(time.Unix(1000, 0)),
			},
		}
	}

	t.Run("marshals to the exact JWT claim set", func(t *testing.T) {
		t.Parallel()

		payload, err := json.Marshal(newClaims())
		require.NoError(t, err)

		var got map[string]any

		require.NoError(t, json.Unmarshal(payload, &got))

		assert.Equal(t, map[string]any{
			"user_id":  float64(42),
			"username": "ada",
			"iss":      "lattice",
			"exp":      float64(2000),
			"iat":      float64(1000),
		}, got)
	})

	t.Run("unmarshals from the JWT claim set", func(t *testing.T) {
		t.Parallel()

		var got models.Claims

		err := json.Unmarshal([]byte(`{"user_id":42,"username":"ada","iss":"lattice"}`), &got)

		require.NoError(t, err)
		assert.Equal(t, int64(42), got.UserID)
		assert.Equal(t, "ada", got.Username)
		assert.Equal(t, "lattice", got.Issuer)
	})
}
