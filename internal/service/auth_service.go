package service

import (
	"context"
	"errors"
	"net/http"

	"github.com/base_go_lang/backend/internal/api/params"
)

// Sentinel errors returned by AuthService methods.
var (
	ErrInvalidCredentials       = errors.New("invalid email or password")
	ErrUserInactive             = errors.New("user account is not active")
	ErrUserLocked               = errors.New("user account is temporarily locked")
	ErrRefreshTokenMissing      = errors.New("refresh token cookie not present")
	ErrInvalidRefreshToken      = errors.New("invalid or expired refresh token")
	ErrInvalidResetToken        = errors.New("invalid or expired reset token")
	ErrCurrentPasswordIncorrect = errors.New("current password is incorrect")
	ErrInvalidVerificationToken = errors.New("invalid or expired verification token")
	ErrInvalidOTP               = errors.New("invalid or expired OTP")
)

// AuthService handles login, token refresh, logout, and password management.
// It is a composite service that owns UserRepo, RefreshTokenRepo, and UserTokenRepo
// directly to support multi-table writes within a single transaction.
type AuthService interface {
	// Login validates credentials and sends a 6-digit OTP to the user's email.
	// Returns a message confirming the OTP was sent — no tokens are issued yet.
	Login(ctx context.Context, req *params.LoginRequest) (*params.LoginOTPResponse, error)

	// VerifyLoginOTP validates the email + OTP, then issues access + refresh tokens.
	// The refresh token is written as an HttpOnly cookie via the ResponseWriter.
	VerifyLoginOTP(ctx context.Context, req *params.VerifyLoginOTPRequest, w http.ResponseWriter, r *http.Request) (*params.LoginResponse, error)

	// Refresh validates the HttpOnly refresh token cookie, rotates the token,
	// and issues a new access token.
	Refresh(ctx context.Context, w http.ResponseWriter, r *http.Request) (*params.LoginResponse, error)

	// Logout revokes the refresh token and clears the cookie.
	Logout(ctx context.Context, w http.ResponseWriter, r *http.Request) error

	// ForgotPassword issues a password-reset token for the given email.
	// Always returns success to avoid leaking whether the email is registered.
	// TODO: token delivery moves to email once mailing service is ready.
	ForgotPassword(ctx context.Context, req *params.ForgotPasswordRequest) (*params.ForgotPasswordResponse, error)

	// ValidateResetToken checks whether a password-reset token is valid (exists, not used, not expired).
	// Does NOT consume the token.
	ValidateResetToken(ctx context.Context, rawToken string) error

	// ResetPassword validates the reset token and replaces the user's password.
	ResetPassword(ctx context.Context, req *params.ResetPasswordRequest) error

	// ChangePassword verifies the current password then replaces it.
	// userID is the authenticated caller's ID from the JWT context.
	ChangePassword(ctx context.Context, userID string, req *params.ChangePasswordRequest) error

	// VerifyEmail validates the email verification token and marks the user's email as verified.
	VerifyEmail(ctx context.Context, token string) error
}
