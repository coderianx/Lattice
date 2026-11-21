package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/coderianx/Lattice/backend/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	bcryptCost int = 12

	refreshTokenTTL time.Duration = 7 * 24 * time.Hour
)

func normalizeRegisterReq(req *models.RegisterReq) {
	req.Name = strings.TrimSpace(req.Name)
	req.Username = strings.TrimSpace(req.Username)
	req.Password = strings.TrimSpace(req.Password)
}

func validateRegisterReq(req *models.RegisterReq) error {
	if req.Name == "" {
		return errors.New("invalid_name")
	}

	if len(req.Username) < 3 || len(req.Username) > 32 {
		return errors.New("invalid_username")
	}

	if len(req.Password) < 8 || len(req.Password) > 72 {
		return errors.New("invalid_password")
	}

	return nil
}

func normalizeLoginReq(req *models.LoginReq) {
	req.Username = strings.TrimSpace(req.Username)
	req.Password = strings.TrimSpace(req.Password)
}

func validateLoginReq(req *models.LoginReq) error {
	if len(req.Username) < 3 || len(req.Username) > 32 {
		return errors.New("invalid_username")
	}

	if len(req.Password) < 8 || len(req.Password) > 72 {
		return errors.New("invalid_password")
	}

	return nil
}

func hashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcryptCost,
	)

	if err != nil {
		return "", err
	}

	return string(hashedPassword), nil
}

func verifyPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword(
		[]byte(hashedPassword),
		[]byte(password),
	)

	return err == nil
}

func generateJwtToken(
	user_id int64,
	username string,
) (string, error) {
	secret := os.Getenv("JWT_SECRET")

	if len(secret) == 0 {
		return "", errors.New("auth: JWT_SECRET is not set in .env")
	}

	claims := models.Claims{
		UserID:   user_id,
		Username: username,

		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: "lattice",
			IssuedAt: jwt.NewNumericDate(
				time.Now(),
			),

			ExpiresAt: jwt.NewNumericDate(
				time.Now().Add(30 * time.Minute),
			),
		},
	}

	access := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	signedToken, err := access.SignedString([]byte(secret))

	if err != nil {
		return "", err
	}

	return signedToken, nil
}

func generateRefreshToken() (string, error) {
	rawToken := make([]byte, 32)

	_, err := rand.Read(rawToken)

	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(rawToken), nil
}

func hashRefreshToken(token string) string {
	tokenHash := sha256.Sum256([]byte(token))

	return hex.EncodeToString(tokenHash[:])
}
