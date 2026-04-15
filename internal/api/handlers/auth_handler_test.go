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
	"github.com/base_go_lang/backend/internal/api/middlewares"
	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/api/validators"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	validators.SetupValidators()
}

func setUserIDInContext(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, middlewares.UserIDKey, userID)
}

// envelope is the standard API response wrapper used in tests.
type envelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data,omitempty"`
	Error   *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func decodeEnvelope(t *testing.T, w *httptest.ResponseRecorder) envelope {
	t.Helper()
	var e envelope
	require.NoError(t, json.NewDecoder(w.Body).Decode(&e))
	return e
}

// ── fake ──────────────────────────────────────────────────────────────────────

type fakeAuthService struct {
	loginResp        *params.LoginOTPResponse
	loginErr         error
	verifyOTPResp    *params.LoginResponse
	verifyOTPErr     error
	refreshResp      *params.LoginResponse
	refreshErr       error
	logoutErr        error
	forgotResp       *params.ForgotPasswordResponse
	forgotErr        error
	validateResetErr error
	resetErr         error
	changeErr        error
	verifyEmailErr   error
}

func (f *fakeAuthService) Login(_ context.Context, _ *params.LoginRequest) (*params.LoginOTPResponse, error) {
	return f.loginResp, f.loginErr
}
func (f *fakeAuthService) VerifyLoginOTP(_ context.Context, _ *params.VerifyLoginOTPRequest, _ http.ResponseWriter, _ *http.Request) (*params.LoginResponse, error) {
	return f.verifyOTPResp, f.verifyOTPErr
}
func (f *fakeAuthService) Refresh(_ context.Context, _ http.ResponseWriter, _ *http.Request) (*params.LoginResponse, error) {
	return f.refreshResp, f.refreshErr
}
func (f *fakeAuthService) Logout(_ context.Context, _ http.ResponseWriter, _ *http.Request) error {
	return f.logoutErr
}
func (f *fakeAuthService) ForgotPassword(_ context.Context, _ *params.ForgotPasswordRequest) (*params.ForgotPasswordResponse, error) {
	return f.forgotResp, f.forgotErr
}
func (f *fakeAuthService) ValidateResetToken(_ context.Context, _ string) error {
	return f.validateResetErr
}
func (f *fakeAuthService) ResetPassword(_ context.Context, _ *params.ResetPasswordRequest) error {
	return f.resetErr
}
func (f *fakeAuthService) ChangePassword(_ context.Context, _ string, _ *params.ChangePasswordRequest) error {
	return f.changeErr
}
func (f *fakeAuthService) VerifyEmail(_ context.Context, _ string) error {
	return f.verifyEmailErr
}

// ── POST /auth/login ──────────────────────────────────────────────────────────

func TestAuthHandler_Login_200_SendsOTP(t *testing.T) {
	svc := &fakeAuthService{
		loginResp: &params.LoginOTPResponse{Message: "a verification code has been sent to your email"},
	}
	h := handlers.NewAuthHandler(svc)

	body, _ := json.Marshal(map[string]string{"email": "user@example.com", "password": "Secret1!"})
	r := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Login(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	e := decodeEnvelope(t, w)
	assert.True(t, e.Success)
	assert.NotNil(t, e.Data)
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
	e := decodeEnvelope(t, w)
	assert.True(t, e.Success)
	assert.NotNil(t, e.Data)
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

func TestAuthHandler_Logout_200(t *testing.T) {
	h := handlers.NewAuthHandler(&fakeAuthService{})

	r := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	w := httptest.NewRecorder()

	h.Logout(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	e := decodeEnvelope(t, w)
	assert.True(t, e.Success)
}

func TestAuthHandler_Logout_InternalError_500(t *testing.T) {
	svc := &fakeAuthService{logoutErr: errors.New("db error")}
	h := handlers.NewAuthHandler(svc)

	r := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	w := httptest.NewRecorder()

	h.Logout(w, r)

	require.Equal(t, http.StatusInternalServerError, w.Code)
}

// ── POST /auth/forgot-password ────────────────────────────────────────────────

func TestAuthHandler_ForgotPassword_200(t *testing.T) {
	svc := &fakeAuthService{
		forgotResp: &params.ForgotPasswordResponse{Message: "if this email is registered, a reset link has been sent"},
	}
	h := handlers.NewAuthHandler(svc)

	body, _ := json.Marshal(map[string]string{"email": "user@example.com"})
	r := httptest.NewRequest(http.MethodPost, "/auth/forgot-password", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.ForgotPassword(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	e := decodeEnvelope(t, w)
	assert.True(t, e.Success)
	assert.NotNil(t, e.Data)
}

func TestAuthHandler_ForgotPassword_ValidationError(t *testing.T) {
	h := handlers.NewAuthHandler(&fakeAuthService{})

	r := httptest.NewRequest(http.MethodPost, "/auth/forgot-password", bytes.NewBufferString(`{"email":"not-an-email"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.ForgotPassword(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAuthHandler_ForgotPassword_InternalError_500(t *testing.T) {
	svc := &fakeAuthService{forgotErr: errors.New("db error")}
	h := handlers.NewAuthHandler(svc)

	body, _ := json.Marshal(map[string]string{"email": "user@example.com"})
	r := httptest.NewRequest(http.MethodPost, "/auth/forgot-password", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.ForgotPassword(w, r)

	require.Equal(t, http.StatusInternalServerError, w.Code)
}

// ── POST /auth/reset-password ─────────────────────────────────────────────────

func TestAuthHandler_ResetPassword_200(t *testing.T) {
	h := handlers.NewAuthHandler(&fakeAuthService{})

	body, _ := json.Marshal(map[string]string{"token": "some-token", "newPassword": "NewSecret1!"})
	r := httptest.NewRequest(http.MethodPost, "/auth/reset-password", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.ResetPassword(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	e := decodeEnvelope(t, w)
	assert.True(t, e.Success)
}

func TestAuthHandler_ResetPassword_InvalidToken_401(t *testing.T) {
	svc := &fakeAuthService{resetErr: service.ErrInvalidResetToken}
	h := handlers.NewAuthHandler(svc)

	body, _ := json.Marshal(map[string]string{"token": "bad-token", "newPassword": "NewSecret1!"})
	r := httptest.NewRequest(http.MethodPost, "/auth/reset-password", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.ResetPassword(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

// ── POST /auth/change-password ────────────────────────────────────────────────

func TestAuthHandler_ChangePassword_NoUserID_401(t *testing.T) {
	h := handlers.NewAuthHandler(&fakeAuthService{})

	body, _ := json.Marshal(map[string]string{"currentPassword": "Secret1!", "newPassword": "NewSecret1!"})
	r := httptest.NewRequest(http.MethodPost, "/auth/change-password", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.ChangePassword(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthHandler_ChangePassword_WrongPassword_401(t *testing.T) {
	svc := &fakeAuthService{changeErr: service.ErrCurrentPasswordIncorrect}
	h := handlers.NewAuthHandler(svc)

	body, _ := json.Marshal(map[string]string{"currentPassword": "Wrong1!", "newPassword": "NewSecret1!"})
	r := httptest.NewRequest(http.MethodPost, "/auth/change-password", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	r = r.WithContext(setUserIDInContext(r.Context(), "some-user-id"))
	w := httptest.NewRecorder()

	h.ChangePassword(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

// ── POST /auth/verify-login-otp ──────────────────────────────────────────────

func TestAuthHandler_VerifyLoginOTP_200(t *testing.T) {
	svc := &fakeAuthService{
		verifyOTPResp: &params.LoginResponse{AccessToken: "jwt.token", ExpiresIn: 3600},
	}
	h := handlers.NewAuthHandler(svc)

	body, _ := json.Marshal(map[string]string{"email": "user@example.com", "otp": "123456"})
	r := httptest.NewRequest(http.MethodPost, "/auth/verify-login-otp", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.VerifyLoginOTP(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	e := decodeEnvelope(t, w)
	assert.True(t, e.Success)
}

func TestAuthHandler_VerifyLoginOTP_InvalidOTP_401(t *testing.T) {
	svc := &fakeAuthService{verifyOTPErr: service.ErrInvalidOTP}
	h := handlers.NewAuthHandler(svc)

	body, _ := json.Marshal(map[string]string{"email": "user@example.com", "otp": "000000"})
	r := httptest.NewRequest(http.MethodPost, "/auth/verify-login-otp", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.VerifyLoginOTP(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

// ── GET /auth/validate-reset-token/{token} ───────────────────────────────────

func TestAuthHandler_ValidateResetToken_200(t *testing.T) {
	h := handlers.NewAuthHandler(&fakeAuthService{})

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("token", "valid-token")
	r := httptest.NewRequest(http.MethodGet, "/auth/validate-reset-token/valid-token", nil)
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	h.ValidateResetToken(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	e := decodeEnvelope(t, w)
	assert.True(t, e.Success)
}

func TestAuthHandler_ValidateResetToken_Invalid_401(t *testing.T) {
	svc := &fakeAuthService{validateResetErr: service.ErrInvalidResetToken}
	h := handlers.NewAuthHandler(svc)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("token", "bad-token")
	r := httptest.NewRequest(http.MethodGet, "/auth/validate-reset-token/bad-token", nil)
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	h.ValidateResetToken(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

// ── GET /auth/verify-email/{token} ───────────────────────────────────────────

func TestAuthHandler_VerifyEmail_200(t *testing.T) {
	h := handlers.NewAuthHandler(&fakeAuthService{})

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("token", "verify-token")
	r := httptest.NewRequest(http.MethodGet, "/auth/verify-email/verify-token", nil)
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	h.VerifyEmail(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	e := decodeEnvelope(t, w)
	assert.True(t, e.Success)
}

func TestAuthHandler_VerifyEmail_Invalid_401(t *testing.T) {
	svc := &fakeAuthService{verifyEmailErr: service.ErrInvalidVerificationToken}
	h := handlers.NewAuthHandler(svc)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("token", "bad-token")
	r := httptest.NewRequest(http.MethodGet, "/auth/verify-email/bad-token", nil)
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	h.VerifyEmail(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthHandler_VerifyEmail_InternalError_500(t *testing.T) {
	svc := &fakeAuthService{verifyEmailErr: errors.New("db error")}
	h := handlers.NewAuthHandler(svc)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("token", "some-token")
	r := httptest.NewRequest(http.MethodGet, "/auth/verify-email/some-token", nil)
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	h.VerifyEmail(w, r)

	require.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestAuthHandler_ResetPassword_InternalError_500(t *testing.T) {
	svc := &fakeAuthService{resetErr: errors.New("db error")}
	h := handlers.NewAuthHandler(svc)

	body, _ := json.Marshal(map[string]string{"token": "tok", "newPassword": "NewSecret1!"})
	r := httptest.NewRequest(http.MethodPost, "/auth/reset-password", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.ResetPassword(w, r)

	require.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestAuthHandler_VerifyLoginOTP_InternalError_500(t *testing.T) {
	svc := &fakeAuthService{verifyOTPErr: errors.New("db error")}
	h := handlers.NewAuthHandler(svc)

	body, _ := json.Marshal(map[string]string{"email": "u@e.com", "otp": "123456"})
	r := httptest.NewRequest(http.MethodPost, "/auth/verify-login-otp", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.VerifyLoginOTP(w, r)

	require.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestAuthHandler_GetUsers_InternalError_500(t *testing.T) {
	svc := &fakeUserService{listErr: errors.New("db error")}
	h := handlers.NewUserHandler(svc)

	r := httptest.NewRequest(http.MethodGet, "/users", nil)
	w := httptest.NewRecorder()

	h.GetUsers(w, r)

	require.Equal(t, http.StatusInternalServerError, w.Code)
}
