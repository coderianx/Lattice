package auth

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/coderianx/Lattice/backend/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestNormalizeRegisterReq(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		req      models.RegisterReq
		expected models.RegisterReq
	}{
		{
			name:     "clean input is unchanged",
			req:      models.RegisterReq{Name: "Ada Lovelace", Username: "ada", Password: "correct horse"},
			expected: models.RegisterReq{Name: "Ada Lovelace", Username: "ada", Password: "correct horse"},
		},
		{
			name:     "surrounding whitespace is trimmed",
			req:      models.RegisterReq{Name: "\t Ada Lovelace \n", Username: " ada ", Password: " correct horse "},
			expected: models.RegisterReq{Name: "Ada Lovelace", Username: "ada", Password: "correct horse"},
		},
		{
			name:     "inner whitespace is preserved",
			req:      models.RegisterReq{Name: "Ada  Lovelace", Username: "ada lovelace", Password: "correct  horse"},
			expected: models.RegisterReq{Name: "Ada  Lovelace", Username: "ada lovelace", Password: "correct  horse"},
		},
		{
			name:     "whitespace-only input becomes empty",
			req:      models.RegisterReq{Name: "  ", Username: "\t", Password: " "},
			expected: models.RegisterReq{Name: "", Username: "", Password: ""},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			normalizeRegisterReq(&tt.req)

			assert.Equal(t, tt.expected, tt.req)
		})
	}
}

func TestValidateRegisterReq(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		req     models.RegisterReq
		wantErr string
	}{
		{
			name:    "valid request",
			req:     models.RegisterReq{Name: "Ada Lovelace", Username: "ada", Password: "correct horse"},
			wantErr: "",
		},
		{
			name:    "empty name",
			req:     models.RegisterReq{Name: "", Username: "ada", Password: "correct horse"},
			wantErr: "invalid_name",
		},
		{
			name:    "empty username",
			req:     models.RegisterReq{Name: "Ada Lovelace", Username: "", Password: "correct horse"},
			wantErr: "invalid_username",
		},
		{
			name:    "empty password",
			req:     models.RegisterReq{Name: "Ada Lovelace", Username: "ada", Password: ""},
			wantErr: "invalid_password",
		},
		{
			name:    "username at minimum length (3)",
			req:     models.RegisterReq{Name: "Ada Lovelace", Username: "abc", Password: "correct horse"},
			wantErr: "",
		},
		{
			name:    "username below minimum length",
			req:     models.RegisterReq{Name: "Ada Lovelace", Username: "ab", Password: "correct horse"},
			wantErr: "invalid_username",
		},
		{
			name:    "username at maximum length (32)",
			req:     models.RegisterReq{Name: "Ada Lovelace", Username: strings.Repeat("a", 32), Password: "correct horse"},
			wantErr: "",
		},
		{
			name:    "username above maximum length",
			req:     models.RegisterReq{Name: "Ada Lovelace", Username: strings.Repeat("a", 33), Password: "correct horse"},
			wantErr: "invalid_username",
		},
		{
			name:    "password at minimum length (8)",
			req:     models.RegisterReq{Name: "Ada Lovelace", Username: "ada", Password: "12345678"},
			wantErr: "",
		},
		{
			name:    "password below minimum length",
			req:     models.RegisterReq{Name: "Ada Lovelace", Username: "ada", Password: "1234567"},
			wantErr: "invalid_password",
		},
		{
			name:    "password at maximum length (72)",
			req:     models.RegisterReq{Name: "Ada Lovelace", Username: "ada", Password: strings.Repeat("x", 72)},
			wantErr: "",
		},
		{
			name:    "password above maximum length",
			req:     models.RegisterReq{Name: "Ada Lovelace", Username: "ada", Password: strings.Repeat("x", 73)},
			wantErr: "invalid_password",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := validateRegisterReq(&tt.req)

			if tt.wantErr == "" {
				require.NoError(t, err)

				return
			}

			require.Error(t, err)
			assert.Equal(t, tt.wantErr, err.Error())
		})
	}
}

func TestNormalizeLoginReq(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		req      models.LoginReq
		expected models.LoginReq
	}{
		{
			name:     "clean input is unchanged",
			req:      models.LoginReq{Username: "ada", Password: "correct horse"},
			expected: models.LoginReq{Username: "ada", Password: "correct horse"},
		},
		{
			name:     "surrounding whitespace is trimmed",
			req:      models.LoginReq{Username: " ada ", Password: "\tcorrect horse\n"},
			expected: models.LoginReq{Username: "ada", Password: "correct horse"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			normalizeLoginReq(&tt.req)

			assert.Equal(t, tt.expected, tt.req)
		})
	}
}

func TestValidateLoginReq(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		req     models.LoginReq
		wantErr string
	}{
		{
			name:    "valid request",
			req:     models.LoginReq{Username: "ada", Password: "correct horse"},
			wantErr: "",
		},
		{
			name:    "username below minimum length",
			req:     models.LoginReq{Username: "ab", Password: "correct horse"},
			wantErr: "invalid_username",
		},
		{
			name:    "username above maximum length",
			req:     models.LoginReq{Username: strings.Repeat("a", 33), Password: "correct horse"},
			wantErr: "invalid_username",
		},
		{
			name:    "password below minimum length",
			req:     models.LoginReq{Username: "ada", Password: "1234567"},
			wantErr: "invalid_password",
		},
		{
			name:    "password above maximum length",
			req:     models.LoginReq{Username: "ada", Password: strings.Repeat("x", 73)},
			wantErr: "invalid_password",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := validateLoginReq(&tt.req)

			if tt.wantErr == "" {
				require.NoError(t, err)

				return
			}

			require.Error(t, err)
			assert.Equal(t, tt.wantErr, err.Error())
		})
	}
}

func TestHashPassword(t *testing.T) {
	// Drop the bcrypt cost so unit tests stay fast; production keeps bcryptCost = 12.
	origCost := bcryptCost
	bcryptCost = bcrypt.MinCost
	t.Cleanup(func() { bcryptCost = origCost })

	t.Run("hash verifies against the original password", func(t *testing.T) {
		hashed, err := hashPassword("correct horse battery staple")

		require.NoError(t, err)
		assert.True(t, verifyPassword(hashed, "correct horse battery staple"))
	})

	t.Run("hash does not verify against a different password", func(t *testing.T) {
		hashed, err := hashPassword("correct horse battery staple")

		require.NoError(t, err)
		assert.False(t, verifyPassword(hashed, "wrong horse"))
	})

	t.Run("same password hashes differently due to salt", func(t *testing.T) {
		first, err := hashPassword("correct horse battery staple")
		require.NoError(t, err)

		second, err := hashPassword("correct horse battery staple")
		require.NoError(t, err)

		assert.NotEqual(t, first, second)
	})

	t.Run("rejects passwords above the 72-byte bcrypt limit", func(t *testing.T) {
		_, err := hashPassword(strings.Repeat("x", 73))

		require.Error(t, err)
		assert.ErrorIs(t, err, bcrypt.ErrPasswordTooLong)
	})
}

func TestVerifyPassword(t *testing.T) {
	t.Parallel()

	stored, err := bcrypt.GenerateFromPassword([]byte("correct horse battery staple"), bcrypt.MinCost)
	require.NoError(t, err)

	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{"matching password returns true", "correct horse battery staple", true},
		{"wrong password returns false", "wrong horse", false},
		{"empty password returns false", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, verifyPassword(string(stored), tt.password))
		})
	}

	t.Run("malformed stored hash returns false", func(t *testing.T) {
		t.Parallel()

		assert.False(t, verifyPassword("not-a-bcrypt-hash", "correct horse battery staple"))
	})

	t.Run("plaintext in place of hash returns false", func(t *testing.T) {
		t.Parallel()

		assert.False(t, verifyPassword("correct horse battery staple", "correct horse battery staple"))
	})
}

func TestGenerateJwtToken(t *testing.T) {
	// t.Setenv keeps this test sequential: it mutates process environment.
	t.Setenv("JWT_SECRET", "unit-test-secret")

	token, err := generateJwtToken(42, "ada")

	require.NoError(t, err)
	require.NotEmpty(t, token)

	claims := parseJwtWithSecret(t, token, "unit-test-secret")

	t.Run("carries custom claims", func(t *testing.T) {
		assert.Equal(t, int64(42), claims.UserID)
		assert.Equal(t, "ada", claims.Username)
	})

	t.Run("identifies the issuer", func(t *testing.T) {
		assert.Equal(t, "lattice", claims.Issuer)
	})

	t.Run("expires in thirty minutes", func(t *testing.T) {
		require.NotNil(t, claims.ExpiresAt)

		remaining := claims.ExpiresAt.Sub(time.Now())

		assert.Greater(t, remaining, 29*time.Minute)
		assert.Less(t, remaining, 31*time.Minute)
	})

	t.Run("was issued now", func(t *testing.T) {
		require.NotNil(t, claims.IssuedAt)

		assert.WithinDuration(t, time.Now(), claims.IssuedAt.Time, time.Minute)
	})

	t.Run("rejects a mismatching secret", func(t *testing.T) {
		_, err := jwt.ParseWithClaims(
			token,
			&models.Claims{},
			func(*jwt.Token) (any, error) { return []byte("attacker-secret"), nil },
			jwt.WithValidMethods([]string{"HS256"}),
		)

		require.Error(t, err)
	})
}

func parseJwtWithSecret(t *testing.T, token, secret string) *models.Claims {
	t.Helper()

	parsed, err := jwt.ParseWithClaims(
		token,
		&models.Claims{},
		func(*jwt.Token) (any, error) { return []byte(secret), nil },
		jwt.WithValidMethods([]string{"HS256"}),
	)

	require.NoError(t, err)
	require.True(t, parsed.Valid)

	claims, ok := parsed.Claims.(*models.Claims)
	require.True(t, ok)

	return claims
}

func TestGenerateJwtToken_MissingSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "")

	_, err := generateJwtToken(1, "ada")

	require.Error(t, err)
	assert.Equal(t, "auth: JWT_SECRET is not set in .env", err.Error())
}

func TestGenerateRefreshToken(t *testing.T) {
	t.Parallel()

	t.Run("returns a 43-character base64url token", func(t *testing.T) {
		t.Parallel()

		token, err := generateRefreshToken()

		require.NoError(t, err)
		assert.Regexp(t, `^[A-Za-z0-9_-]{43}$`, token)

		raw, err := base64.RawURLEncoding.DecodeString(token)
		require.NoError(t, err)
		assert.Len(t, raw, 32)
	})

	t.Run("generates unique tokens", func(t *testing.T) {
		t.Parallel()

		const count = 1000

		seen := make(map[string]struct{}, count)

		for range count {
			token, err := generateRefreshToken()
			require.NoError(t, err)

			seen[token] = struct{}{}
		}

		assert.Len(t, seen, count)
	})
}

func TestHashRefreshToken(t *testing.T) {
	t.Parallel()

	t.Run("known SHA-256 vector", func(t *testing.T) {
		t.Parallel()

		assert.Equal(
			t,
			"2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824",
			hashRefreshToken("hello"),
		)
	})

	t.Run("empty input vector", func(t *testing.T) {
		t.Parallel()

		assert.Equal(
			t,
			"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
			hashRefreshToken(""),
		)
	})

	t.Run("output is 64 lowercase hex characters", func(t *testing.T) {
		t.Parallel()

		got := hashRefreshToken("lattice")

		assert.Len(t, got, 64)

		for _, c := range got {
			if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
				t.Errorf("hashRefreshToken produced non-hex character %q in %q", c, got)

				return
			}
		}
	})

	t.Run("different inputs produce different hashes", func(t *testing.T) {
		t.Parallel()

		assert.NotEqual(t, hashRefreshToken("hello"), hashRefreshToken("world"))
	})
}

func FuzzHashRefreshToken(f *testing.F) {
	f.Add("hello")
	f.Add("")

	f.Fuzz(func(t *testing.T, input string) {
		first := hashRefreshToken(input)
		second := hashRefreshToken(input)

		if first != second {
			t.Fatalf("hashRefreshToken is not deterministic for %q", input)
		}

		if len(first) != 64 {
			t.Fatalf("hashRefreshToken(%q) length = %d, want 64", input, len(first))
		}

		for _, c := range first {
			if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
				t.Fatalf("hashRefreshToken(%q) produced non-hex character %q", input, c)
			}
		}
	})
}

func FuzzNormalizeRegisterReq(f *testing.F) {
	f.Add(" ada ", " user ", " pass ")
	f.Add("", "\tfoo\n", "  ")

	f.Fuzz(func(t *testing.T, name, username, password string) {
		req := models.RegisterReq{Name: name, Username: username, Password: password}

		normalizeRegisterReq(&req)

		if req.Name != strings.TrimSpace(name) {
			t.Fatalf("Name = %q, want %q", req.Name, strings.TrimSpace(name))
		}

		if req.Username != strings.TrimSpace(username) {
			t.Fatalf("Username = %q, want %q", req.Username, strings.TrimSpace(username))
		}

		if req.Password != strings.TrimSpace(password) {
			t.Fatalf("Password = %q, want %q", req.Password, strings.TrimSpace(password))
		}
	})
}

func FuzzValidateRegisterReq(f *testing.F) {
	f.Add("Ada", "ada", "correct horse")
	f.Add("", "ab", "short")

	f.Fuzz(func(t *testing.T, name, username, password string) {
		err := validateRegisterReq(&models.RegisterReq{Name: name, Username: username, Password: password})

		if err == nil {
			if name == "" {
				t.Fatalf("accepted empty name")
			}

			if len(username) < 3 || len(username) > 32 {
				t.Fatalf("accepted out-of-range username %q", username)
			}

			if len(password) < 8 || len(password) > 72 {
				t.Fatalf("accepted out-of-range password of length %d", len(password))
			}

			return
		}

		switch err.Error() {
		case "invalid_name", "invalid_username", "invalid_password":
		default:
			t.Fatalf("unknown error code %q", err.Error())
		}
	})
}
