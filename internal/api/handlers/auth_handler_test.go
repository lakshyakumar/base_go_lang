package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/api/validators"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	validators.SetupValidators()
}

// ── fake ──────────────────────────────────────────────────────────────────────

type fakeAuthService struct {
	loginResp   *params.LoginResponse
	loginErr    error
	refreshResp *params.LoginResponse
	refreshErr  error
	logoutErr   error
}

func (f *fakeAuthService) Login(_ context.Context, _ *params.LoginRequest, _ http.ResponseWriter, _ *http.Request) (*params.LoginResponse, error) {
	return f.loginResp, f.loginErr
}
func (f *fakeAuthService) Refresh(_ context.Context, _ http.ResponseWriter, _ *http.Request) (*params.LoginResponse, error) {
	return f.refreshResp, f.refreshErr
}
func (f *fakeAuthService) Logout(_ context.Context, _ http.ResponseWriter, _ *http.Request) error {
	return f.logoutErr
}

// ── POST /auth/login ──────────────────────────────────────────────────────────

func TestAuthHandler_Login_200(t *testing.T) {
	svc := &fakeAuthService{
		loginResp: &params.LoginResponse{AccessToken: "jwt.token.here", ExpiresIn: 3600},
	}
	h := handlers.NewAuthHandler(svc)

	body, _ := json.Marshal(map[string]string{"email": "user@example.com", "password": "Secret1!"})
	r := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Login(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	var resp params.LoginResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, "jwt.token.here", resp.AccessToken)
}

func TestAuthHandler_Login_ValidationError(t *testing.T) {
	h := handlers.NewAuthHandler(&fakeAuthService{})

	r := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(`{"email":"bad"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Login(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAuthHandler_Login_InvalidCredentials_401(t *testing.T) {
	svc := &fakeAuthService{loginErr: service.ErrInvalidCredentials}
	h := handlers.NewAuthHandler(svc)

	body, _ := json.Marshal(map[string]string{"email": "x@x.com", "password": "Secret1!"})
	r := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Login(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthHandler_Login_InactiveUser_403(t *testing.T) {
	svc := &fakeAuthService{loginErr: service.ErrUserInactive}
	h := handlers.NewAuthHandler(svc)

	body, _ := json.Marshal(map[string]string{"email": "x@x.com", "password": "Secret1!"})
	r := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Login(w, r)

	require.Equal(t, http.StatusForbidden, w.Code)
}

func TestAuthHandler_Login_LockedUser_403(t *testing.T) {
	svc := &fakeAuthService{loginErr: service.ErrUserLocked}
	h := handlers.NewAuthHandler(svc)

	body, _ := json.Marshal(map[string]string{"email": "x@x.com", "password": "Secret1!"})
	r := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Login(w, r)

	require.Equal(t, http.StatusForbidden, w.Code)
}

func TestAuthHandler_Login_InternalError_500(t *testing.T) {
	svc := &fakeAuthService{loginErr: errors.New("db exploded")}
	h := handlers.NewAuthHandler(svc)

	body, _ := json.Marshal(map[string]string{"email": "x@x.com", "password": "Secret1!"})
	r := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Login(w, r)

	require.Equal(t, http.StatusInternalServerError, w.Code)
}

// ── POST /auth/refresh ────────────────────────────────────────────────────────

func TestAuthHandler_Refresh_200(t *testing.T) {
	svc := &fakeAuthService{
		refreshResp: &params.LoginResponse{AccessToken: "new.jwt.token", ExpiresIn: 3600},
	}
	h := handlers.NewAuthHandler(svc)

	r := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	w := httptest.NewRecorder()

	h.Refresh(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	var resp params.LoginResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, "new.jwt.token", resp.AccessToken)
}

func TestAuthHandler_Refresh_MissingToken_401(t *testing.T) {
	svc := &fakeAuthService{refreshErr: service.ErrRefreshTokenMissing}
	h := handlers.NewAuthHandler(svc)

	r := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	w := httptest.NewRecorder()

	h.Refresh(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthHandler_Refresh_InvalidToken_401(t *testing.T) {
	svc := &fakeAuthService{refreshErr: service.ErrInvalidRefreshToken}
	h := handlers.NewAuthHandler(svc)

	r := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	w := httptest.NewRecorder()

	h.Refresh(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

// ── POST /auth/logout ─────────────────────────────────────────────────────────

func TestAuthHandler_Logout_204(t *testing.T) {
	h := handlers.NewAuthHandler(&fakeAuthService{})

	r := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	w := httptest.NewRecorder()

	h.Logout(w, r)

	require.Equal(t, http.StatusNoContent, w.Code)
}

func TestAuthHandler_Logout_InternalError_500(t *testing.T) {
	svc := &fakeAuthService{logoutErr: errors.New("db error")}
	h := handlers.NewAuthHandler(svc)

	r := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	w := httptest.NewRecorder()

	h.Logout(w, r)

	require.Equal(t, http.StatusInternalServerError, w.Code)
}
