// Package models holds the wire types of the Lattice API: request bodies,
// the JWT claims carried by access tokens, and the JSON contracts they
// define.
package models

import "github.com/golang-jwt/jwt/v5"

// RegisterReq is the request body of POST /api/v1/auth/register.
type RegisterReq struct {
	// Name is the display name of the new account.
	Name string `json:"name"`
	// Username is the unique login name of the new account.
	Username string `json:"username"`
	// Password is the plain-text password; it is hashed before storage.
	Password string `json:"password"`
}

// LoginReq is the request body of POST /api/v1/auth/login.
type LoginReq struct {
	// Username is the login name of the account.
	Username string `json:"username"`
	// Password is the plain-text password of the account.
	Password string `json:"password"`
}

// RefreshReq is the request body of POST /api/v1/auth/refresh.
type RefreshReq struct {
	// RefreshToken is the opaque token issued by a previous login or
	// refresh. Refresh tokens are single-use.
	RefreshToken string `json:"refresh_token"`
}

// Claims are the custom claims of a Lattice access token: the identity of
// the user it was issued for, carried alongside the standard registered
// claims.
type Claims struct {
	// UserID identifies the account the token was issued for.
	UserID int64 `json:"user_id"`
	// Username is the login name the token was issued for.
	Username string `json:"username"`

	jwt.RegisteredClaims
}
