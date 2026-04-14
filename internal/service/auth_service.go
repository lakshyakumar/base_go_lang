package service

import (
	"context"
	"net/http"

	"github.com/base_go_lang/backend/internal/api/params"
)

// AuthService handles login, token refresh, and logout.
// It is a composite service that owns UserRepo and RefreshTokenRepo directly
// to support multi-table writes within a single transaction.
type AuthService interface {
	// Login validates credentials and issues an access token + refresh token.
	// The refresh token is written as an HttpOnly cookie via the ResponseWriter.
	Login(ctx context.Context, req *params.LoginRequest, w http.ResponseWriter, r *http.Request) (*params.LoginResponse, error)

	// Refresh validates the HttpOnly refresh token cookie, rotates the token,
	// and issues a new access token.
	Refresh(ctx context.Context, w http.ResponseWriter, r *http.Request) (*params.LoginResponse, error)

	// Logout revokes the refresh token and clears the cookie.
	Logout(ctx context.Context, w http.ResponseWriter, r *http.Request) error
}
