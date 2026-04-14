package handlers

import (
	"errors"
	"net/http"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/api/validators"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/base_go_lang/backend/pkg/logger"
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
//	@Summary		Login
//	@Description	Validates credentials. Returns a signed access token and sets an HttpOnly refresh token cookie.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		params.LoginRequest	true	"Login credentials"
//	@Success		200		{object}	params.LoginResponse
//	@Failure		400		{object}	map[string]string
//	@Failure		401		{object}	map[string]string
//	@Failure		403		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req params.LoginRequest
	if err := validators.BindAndValidate(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody("VALIDATION_ERROR", err.Error()))
		return
	}

	resp, err := h.authService.Login(r.Context(), &req, w, r)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCredentials):
			writeJSON(w, http.StatusUnauthorized, errorBody("UNAUTHORIZED", "invalid email or password"))
		case errors.Is(err, service.ErrUserInactive):
			writeJSON(w, http.StatusForbidden, errorBody("FORBIDDEN", "account is not active"))
		case errors.Is(err, service.ErrUserLocked):
			writeJSON(w, http.StatusForbidden, errorBody("FORBIDDEN", "account is temporarily locked"))
		default:
			logger.Log.Errorf("AuthHandler -> Login: %v", err)
			writeJSON(w, http.StatusInternalServerError, errorBody("INTERNAL_ERROR", "login failed"))
		}
		return
	}
	writeJSON(w, http.StatusOK, resp)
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
			writeJSON(w, http.StatusUnauthorized, errorBody("UNAUTHORIZED", "invalid or missing refresh token"))
		case errors.Is(err, service.ErrUserInactive):
			writeJSON(w, http.StatusForbidden, errorBody("FORBIDDEN", "account is not active"))
		default:
			logger.Log.Errorf("AuthHandler -> Refresh: %v", err)
			writeJSON(w, http.StatusInternalServerError, errorBody("INTERNAL_ERROR", "token refresh failed"))
		}
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// Logout godoc
//
//	@Summary		Logout
//	@Description	Revokes the refresh token and clears the HttpOnly cookie.
//	@Tags			auth
//	@Success		204	"No Content"
//	@Failure		500	{object}	map[string]string
//	@Router			/auth/logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.authService.Logout(r.Context(), w, r); err != nil {
		logger.Log.Errorf("AuthHandler -> Logout: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorBody("INTERNAL_ERROR", "logout failed"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
