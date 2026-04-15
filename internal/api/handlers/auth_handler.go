package handlers

import (
	"errors"
	"net/http"

	"github.com/base_go_lang/backend/internal/api/middlewares"
	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/api/validators"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/go-chi/chi/v5"
)

// AuthHandler handles HTTP requests for the auth domain.
type AuthHandler struct {
	authService service.AuthService
}

// NewAuthHandler returns an AuthHandler wired to the given service.
func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Login godoc
//
//	@Summary		Login (step 1)
//	@Description	Validates credentials and sends a 6-digit OTP to the user's email. Call /auth/verify-login-otp with the code to complete login.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		params.LoginRequest	true	"Login credentials"
//	@Success		200		{object}	params.LoginOTPResponse
//	@Failure		400		{object}	map[string]string
//	@Failure		401		{object}	map[string]string
//	@Failure		403		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req params.LoginRequest
	if err := validators.BindAndValidate(r, &req); err != nil {
		writeValidationError(w, r, err)
		return
	}

	resp, err := h.authService.Login(r.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCredentials):
			writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "invalid email or password")
		case errors.Is(err, service.ErrUserInactive):
			writeError(w, r, http.StatusForbidden, "FORBIDDEN", "account is not active")
		case errors.Is(err, service.ErrUserLocked):
			writeError(w, r, http.StatusForbidden, "FORBIDDEN", "account is temporarily locked")
		default:
			logger.Log.Errorf("AuthHandler -> Login: %v", err)
			writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "login failed")
		}
		return
	}
	writeSuccess(w, r, http.StatusOK, resp)
}

// VerifyLoginOTP godoc
//
//	@Summary		Verify login OTP (step 2)
//	@Description	Validates the email + OTP code. Returns a signed access token and sets an HttpOnly refresh token cookie.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		params.VerifyLoginOTPRequest	true	"Email and OTP"
//	@Success		200		{object}	params.LoginResponse
//	@Failure		400		{object}	map[string]string
//	@Failure		401		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/auth/verify-login-otp [post]
func (h *AuthHandler) VerifyLoginOTP(w http.ResponseWriter, r *http.Request) {
	var req params.VerifyLoginOTPRequest
	if err := validators.BindAndValidate(r, &req); err != nil {
		writeValidationError(w, r, err)
		return
	}

	resp, err := h.authService.VerifyLoginOTP(r.Context(), &req, w, r)
	if err != nil {
		if errors.Is(err, service.ErrInvalidOTP) {
			writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired OTP")
			return
		}
		logger.Log.Errorf("AuthHandler -> VerifyLoginOTP: %v", err)
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "OTP verification failed")
		return
	}
	writeSuccess(w, r, http.StatusOK, resp)
}

// Refresh godoc
//
//	@Summary		Refresh access token
//	@Description	Validates the HttpOnly refresh token cookie, rotates the token, and returns a new access token.
//	@Tags			auth
//	@Produce		json
//	@Success		200	{object}	params.LoginResponse
//	@Failure		401	{object}	map[string]string
//	@Failure		403	{object}	map[string]string
//	@Failure		500	{object}	map[string]string
//	@Router			/auth/refresh [post]
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	resp, err := h.authService.Refresh(r.Context(), w, r)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrRefreshTokenMissing),
			errors.Is(err, service.ErrInvalidRefreshToken):
			writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or missing refresh token")
		case errors.Is(err, service.ErrUserInactive):
			writeError(w, r, http.StatusForbidden, "FORBIDDEN", "account is not active")
		default:
			logger.Log.Errorf("AuthHandler -> Refresh: %v", err)
			writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "token refresh failed")
		}
		return
	}
	writeSuccess(w, r, http.StatusOK, resp)
}

// Logout godoc
//
//	@Summary		Logout
//	@Description	Revokes the refresh token and clears the HttpOnly cookie.
//	@Tags			auth
//	@Produce		json
//	@Success		200	{object}	map[string]string
//	@Failure		500	{object}	map[string]string
//	@Router			/auth/logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.authService.Logout(r.Context(), w, r); err != nil {
		logger.Log.Errorf("AuthHandler -> Logout: %v", err)
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "logout failed")
		return
	}
	writeSuccess(w, r, http.StatusOK, nil)
}

// ForgotPassword godoc
//
//	@Summary		Forgot password
//	@Description	Issues a password-reset token. Always returns 200 to avoid leaking whether the email is registered.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		params.ForgotPasswordRequest	true	"Email address"
//	@Success		200		{object}	params.ForgotPasswordResponse
//	@Failure		400		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/auth/forgot-password [post]
func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req params.ForgotPasswordRequest
	if err := validators.BindAndValidate(r, &req); err != nil {
		writeValidationError(w, r, err)
		return
	}

	resp, err := h.authService.ForgotPassword(r.Context(), &req)
	if err != nil {
		logger.Log.Errorf("AuthHandler -> ForgotPassword: %v", err)
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "forgot password request failed")
		return
	}
	writeSuccess(w, r, http.StatusOK, resp)
}

// ValidateResetToken godoc
//
//	@Summary		Validate password-reset token
//	@Description	Checks whether the token is valid (exists, not used, not expired). Does not consume it.
//	@Tags			auth
//	@Produce		json
//	@Param			token	path	string	true	"Reset token"
//	@Success		200		{object}	map[string]string
//	@Failure		401		{object}	map[string]string
//	@Router			/auth/validate-reset-token/{token} [get]
func (h *AuthHandler) ValidateResetToken(w http.ResponseWriter, r *http.Request) {
	rawToken := chi.URLParam(r, "token")
	if rawToken == "" {
		writeError(w, r, http.StatusBadRequest, "BAD_REQUEST", "reset token is required")
		return
	}

	if err := h.authService.ValidateResetToken(r.Context(), rawToken); err != nil {
		writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired reset token")
		return
	}
	writeSuccess(w, r, http.StatusOK, nil)
}

// ResetPassword godoc
//
//	@Summary		Reset password
//	@Description	Validates the reset token and sets a new password.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body	params.ResetPasswordRequest	true	"Reset token and new password"
//	@Success		200		{object}	map[string]string
//	@Failure		400		{object}	map[string]string
//	@Failure		401		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/auth/reset-password [post]
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req params.ResetPasswordRequest
	if err := validators.BindAndValidate(r, &req); err != nil {
		writeValidationError(w, r, err)
		return
	}

	if err := h.authService.ResetPassword(r.Context(), &req); err != nil {
		if errors.Is(err, service.ErrInvalidResetToken) {
			writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired reset token")
			return
		}
		logger.Log.Errorf("AuthHandler -> ResetPassword: %v", err)
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "password reset failed")
		return
	}
	writeSuccess(w, r, http.StatusOK, nil)
}

// ChangePassword godoc
//
//	@Summary		Change password
//	@Description	Verifies the current password then sets a new one. Requires a valid Bearer access token.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body	params.ChangePasswordRequest	true	"Current and new password"
//	@Success		200		{object}	map[string]string
//	@Failure		400		{object}	map[string]string
//	@Failure		401		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Security	BearerAuth
//	@Router			/auth/change-password [post]
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var req params.ChangePasswordRequest
	if err := validators.BindAndValidate(r, &req); err != nil {
		writeValidationError(w, r, err)
		return
	}

	userID := middlewares.UserIDFromContext(r.Context())
	if userID == "" {
		writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "missing authentication")
		return
	}

	if err := h.authService.ChangePassword(r.Context(), userID, &req); err != nil {
		switch {
		case errors.Is(err, service.ErrCurrentPasswordIncorrect):
			writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "current password is incorrect")
		case errors.Is(err, repository.ErrUserNotFound):
			writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "user not found")
		default:
			logger.Log.Errorf("AuthHandler -> ChangePassword: %v", err)
			writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "password change failed")
		}
		return
	}
	writeSuccess(w, r, http.StatusOK, nil)
}

// VerifyEmail godoc
//
//	@Summary		Verify email address
//	@Description	Validates the email verification token from the URL and marks the user's email as verified.
//	@Tags			auth
//	@Produce		json
//	@Param			token	path	string	true	"Verification token"
//	@Success		200		{object}	map[string]string
//	@Failure		401		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/auth/verify-email/{token} [get]
func (h *AuthHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	rawToken := chi.URLParam(r, "token")
	if rawToken == "" {
		writeError(w, r, http.StatusBadRequest, "BAD_REQUEST", "verification token is required")
		return
	}

	if err := h.authService.VerifyEmail(r.Context(), rawToken); err != nil {
		if errors.Is(err, service.ErrInvalidVerificationToken) {
			writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired verification token")
			return
		}
		logger.Log.Errorf("AuthHandler -> VerifyEmail: %v", err)
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "email verification failed")
		return
	}
	writeSuccess(w, r, http.StatusOK, nil)
}
