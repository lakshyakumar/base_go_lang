package service_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ── fakeUserService ──────────────────────────────────────────────────────────

type fakeAuthUserService struct {
	validateUserID  uuid.UUID
	validateErr     error
	getResp         *params.UserResponse
	getErr          error
	getByEmailResp  *params.UserResponse
	getByEmailErr   error
	verifyPwErr     error
	updatePwErr     error
	markVerifiedErr error
	recordLoginErr  error
}

func (f *fakeAuthUserService) CreateUser(_ context.Context, _ *params.CreateUserRequest) (*params.CreateUserResponse, error) {
	return nil, nil
}
func (f *fakeAuthUserService) GetUser(_ context.Context, _ string) (*params.UserResponse, error) {
	return f.getResp, f.getErr
}
func (f *fakeAuthUserService) GetUserByEmail(_ context.Context, _ string) (*params.UserResponse, error) {
	return f.getByEmailResp, f.getByEmailErr
}
func (f *fakeAuthUserService) GetUsers(_ context.Context, _ params.PaginationConditions) (*params.GetUsersResponse, error) {
	return nil, nil
}
func (f *fakeAuthUserService) UpdateUser(_ context.Context, _ string, _ *params.UpdateUserRequest) (*params.UserResponse, error) {
	return nil, nil
}
func (f *fakeAuthUserService) DeleteUser(_ context.Context, _ string) error { return nil }
func (f *fakeAuthUserService) ValidateCredentials(_ context.Context, _, _ string) (uuid.UUID, error) {
	return f.validateUserID, f.validateErr
}
func (f *fakeAuthUserService) VerifyPassword(_ context.Context, _ uuid.UUID, _ string) error {
	return f.verifyPwErr
}
func (f *fakeAuthUserService) UpdatePassword(_ context.Context, _ uuid.UUID, _ string) error {
	return f.updatePwErr
}
func (f *fakeAuthUserService) MarkEmailVerified(_ context.Context, _ uuid.UUID) error {
	return f.markVerifiedErr
}
func (f *fakeAuthUserService) RecordSuccessfulLogin(_ context.Context, _ uuid.UUID) error {
	return f.recordLoginErr
}

// ── fakeUserTokenService ─────────────────────────────────────────────────────

type fakeAuthUserTokenService struct {
	createOTPVal   string
	createOTPErr   error
	createTokenVal string
	createTokenErr error
	redeemResp     *models.UserToken
	redeemErr      error
	validateResp   *models.UserToken
	validateErr    error
}

func (f *fakeAuthUserTokenService) CreateToken(_ context.Context, _ uuid.UUID, _ string, _ int) (string, error) {
	return f.createTokenVal, f.createTokenErr
}
func (f *fakeAuthUserTokenService) CreateOTP(_ context.Context, _ uuid.UUID, _ string, _ int) (string, error) {
	return f.createOTPVal, f.createOTPErr
}
func (f *fakeAuthUserTokenService) ValidateToken(_ context.Context, _, _ string) (*models.UserToken, error) {
	return f.validateResp, f.validateErr
}
func (f *fakeAuthUserTokenService) RedeemToken(_ context.Context, _, _ string) (*models.UserToken, error) {
	return f.redeemResp, f.redeemErr
}

// ── fakeRefreshTokenService ──────────────────────────────────────────────────

type fakeRefreshTokenService struct {
	createVal    string
	createErr    error
	getResp      *models.RefreshToken
	getErr       error
	revokeErr    error
	revokeAllErr error
}

func (f *fakeRefreshTokenService) CreateRefreshToken(_ context.Context, _ uuid.UUID, _ int, _, _ string) (string, error) {
	return f.createVal, f.createErr
}
func (f *fakeRefreshTokenService) GetByRawToken(_ context.Context, _ string) (*models.RefreshToken, error) {
	return f.getResp, f.getErr
}
func (f *fakeRefreshTokenService) RevokeToken(_ context.Context, _ uuid.UUID) error {
	return f.revokeErr
}
func (f *fakeRefreshTokenService) RevokeAllUserTokens(_ context.Context, _ uuid.UUID) error {
	return f.revokeAllErr
}

// ── fakeEmailService (shared with user_service_test.go) ──────────────────────

type fakeEmailService struct {
	sendErr error
}

func (f *fakeEmailService) VerifySMTP() error { return nil }
func (f *fakeEmailService) SendPasswordResetEmail(_ context.Context, _, _ string) error {
	return f.sendErr
}
func (f *fakeEmailService) SendEmailVerificationEmail(_ context.Context, _, _ string) error {
	return f.sendErr
}
func (f *fakeEmailService) SendLoginOTPEmail(_ context.Context, _, _ string) error {
	return f.sendErr
}
func (f *fakeEmailService) Name() string       { return "email" }
func (f *fakeEmailService) Init(_ interface{}) {}

// ── fakePermissionService ────────────────────────────────────────────────────

// fakePermissionService satisfies service.PermissionService for AuthService tests.
// AuthService only uses GetRoleSlugsForUser (in issueTokenPair). The other
// methods are stubbed.
type fakePermissionService struct {
	roleSlugs []string
	roleErr   error
}

func (f *fakePermissionService) RegisterAll(_ context.Context, _ []repository.PermissionSeed) error {
	return nil
}
func (f *fakePermissionService) GetRoleSlugsForUser(_ context.Context, _ uuid.UUID) ([]string, error) {
	return f.roleSlugs, f.roleErr
}
func (f *fakePermissionService) ResolveUserPermissions(_ context.Context, _ uuid.UUID) (service.PermissionSet, error) {
	return service.PermissionSet{}, nil
}
func (f *fakePermissionService) HasPermission(_ context.Context, _ uuid.UUID, _, _ string) (bool, error) {
	return false, nil
}
func (f *fakePermissionService) ListAll(_ context.Context, _ params.PaginationConditions) (*params.ListPermissionsResponse, error) {
	return nil, nil
}
func (f *fakePermissionService) Cache() service.PermissionCache { return nil }

// ── helpers ───────────────────────────────────────────────────────────────────

type authDeps struct {
	user        *fakeAuthUserService
	tokens      *fakeAuthUserTokenService
	refresh     *fakeRefreshTokenService
	email       *fakeEmailService
	permissions *fakePermissionService
}

func newAuthDeps() *authDeps {
	return &authDeps{
		user:        &fakeAuthUserService{},
		tokens:      &fakeAuthUserTokenService{},
		refresh:     &fakeRefreshTokenService{},
		email:       &fakeEmailService{},
		permissions: &fakePermissionService{},
	}
}

func (d *authDeps) build() service.AuthService {
	return service.NewAuthService(d.user, d.tokens, d.refresh, d.email, d.permissions, []byte("test-secret-key"), 60, 10080)
}

func sampleActiveUser() *params.UserResponse {
	return &params.UserResponse{
		ID:     uuid.New().String(),
		Email:  "user@example.com",
		Status: "active",
	}
}

// ── Login (step 1) ────────────────────────────────────────────────────────────

func TestAuthService_Login_SendsOTP(t *testing.T) {
	d := newAuthDeps()
	uid := uuid.New()
	d.user.validateUserID = uid
	d.user.getResp = &params.UserResponse{ID: uid.String(), Email: "user@example.com"}
	d.tokens.createOTPVal = "123456"

	resp, err := d.build().Login(context.Background(), &params.LoginRequest{Email: "user@example.com", Password: "Secret1!"})

	require.NoError(t, err)
	assert.NotEmpty(t, resp.Message)
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	d := newAuthDeps()
	d.user.validateErr = service.ErrInvalidPassword

	_, err := d.build().Login(context.Background(), &params.LoginRequest{Email: "u@e.com", Password: "bad"})

	require.ErrorIs(t, err, service.ErrInvalidCredentials)
}

func TestAuthService_Login_UserNotFound(t *testing.T) {
	d := newAuthDeps()
	d.user.validateErr = service.ErrInvalidPassword

	_, err := d.build().Login(context.Background(), &params.LoginRequest{Email: "ghost@e.com", Password: "x"})

	require.ErrorIs(t, err, service.ErrInvalidCredentials)
}

func TestAuthService_Login_InactiveUser(t *testing.T) {
	d := newAuthDeps()
	d.user.validateErr = service.ErrUserDeactivated

	_, err := d.build().Login(context.Background(), &params.LoginRequest{Email: "u@e.com", Password: "x"})

	require.ErrorIs(t, err, service.ErrUserInactive)
}

func TestAuthService_Login_LockedUser(t *testing.T) {
	d := newAuthDeps()
	d.user.validateErr = service.ErrUserTempLocked

	_, err := d.build().Login(context.Background(), &params.LoginRequest{Email: "u@e.com", Password: "x"})

	require.ErrorIs(t, err, service.ErrUserLocked)
}

func TestAuthService_Login_EmailFailureIsFatal(t *testing.T) {
	d := newAuthDeps()
	uid := uuid.New()
	d.user.validateUserID = uid
	d.user.getResp = &params.UserResponse{ID: uid.String(), Email: "u@e.com"}
	d.tokens.createOTPVal = "123456"
	d.email.sendErr = errors.New("smtp down")

	_, err := d.build().Login(context.Background(), &params.LoginRequest{Email: "u@e.com", Password: "x"})

	require.Error(t, err)
}

// ── VerifyLoginOTP (step 2) ──────────────────────────────────────────────────

func TestAuthService_VerifyLoginOTP_Success(t *testing.T) {
	d := newAuthDeps()
	uid := uuid.New()
	d.user.getByEmailResp = &params.UserResponse{ID: uid.String(), Email: "u@e.com"}
	d.tokens.redeemResp = &models.UserToken{ID: uuid.New(), UserID: uid, TokenType: service.TokenTypeTwoFAOTP}
	d.refresh.createVal = "raw-rt"

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/verify-login-otp", nil)

	resp, err := d.build().VerifyLoginOTP(context.Background(), &params.VerifyLoginOTPRequest{Email: "u@e.com", OTP: "123456"}, w, r)

	require.NoError(t, err)
	assert.NotEmpty(t, resp.AccessToken)
	assert.Equal(t, 3600, resp.ExpiresIn)
}

func TestAuthService_VerifyLoginOTP_UserNotFound(t *testing.T) {
	d := newAuthDeps()
	d.user.getByEmailErr = repository.ErrUserNotFound

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/", nil)

	_, err := d.build().VerifyLoginOTP(context.Background(), &params.VerifyLoginOTPRequest{Email: "ghost@e.com", OTP: "111111"}, w, r)

	require.ErrorIs(t, err, service.ErrInvalidOTP)
}

func TestAuthService_VerifyLoginOTP_InvalidOTP(t *testing.T) {
	d := newAuthDeps()
	d.user.getByEmailResp = sampleActiveUser()
	d.tokens.redeemErr = service.ErrTokenInvalid

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/", nil)

	_, err := d.build().VerifyLoginOTP(context.Background(), &params.VerifyLoginOTPRequest{Email: "u@e.com", OTP: "000000"}, w, r)

	require.ErrorIs(t, err, service.ErrInvalidOTP)
}

func TestAuthService_VerifyLoginOTP_OTPBelongsToDifferentUser(t *testing.T) {
	d := newAuthDeps()
	user := sampleActiveUser()
	d.user.getByEmailResp = user
	// Token belongs to a DIFFERENT user
	d.tokens.redeemResp = &models.UserToken{UserID: uuid.New(), TokenType: service.TokenTypeTwoFAOTP}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/", nil)

	_, err := d.build().VerifyLoginOTP(context.Background(), &params.VerifyLoginOTPRequest{Email: user.Email, OTP: "123456"}, w, r)

	require.ErrorIs(t, err, service.ErrInvalidOTP)
}

// ── Refresh ───────────────────────────────────────────────────────────────────

func TestAuthService_Refresh_NoCookie(t *testing.T) {
	d := newAuthDeps()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)

	_, err := d.build().Refresh(context.Background(), w, r)

	require.ErrorIs(t, err, service.ErrRefreshTokenMissing)
}

func TestAuthService_Refresh_TokenNotFound(t *testing.T) {
	d := newAuthDeps()
	d.refresh.getErr = repository.ErrRefreshTokenNotFound

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	r.AddCookie(&http.Cookie{Name: "refresh_token", Value: "bogus"})

	_, err := d.build().Refresh(context.Background(), w, r)

	require.ErrorIs(t, err, service.ErrInvalidRefreshToken)
}

func TestAuthService_Refresh_Success(t *testing.T) {
	d := newAuthDeps()
	uid := uuid.New()
	d.refresh.getResp = &models.RefreshToken{ID: uuid.New(), UserID: uid}
	d.refresh.createVal = "new-rt"
	d.user.getResp = &params.UserResponse{ID: uid.String(), Status: "active"}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	r.AddCookie(&http.Cookie{Name: "refresh_token", Value: "old-rt"})

	resp, err := d.build().Refresh(context.Background(), w, r)

	require.NoError(t, err)
	assert.NotEmpty(t, resp.AccessToken)
}

func TestAuthService_Refresh_UserInactive(t *testing.T) {
	d := newAuthDeps()
	uid := uuid.New()
	d.refresh.getResp = &models.RefreshToken{ID: uuid.New(), UserID: uid}
	d.user.getResp = &params.UserResponse{ID: uid.String(), Status: "inactive"}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	r.AddCookie(&http.Cookie{Name: "refresh_token", Value: "rt"})

	_, err := d.build().Refresh(context.Background(), w, r)

	require.ErrorIs(t, err, service.ErrUserInactive)
}

// ── Logout ────────────────────────────────────────────────────────────────────

func TestAuthService_Logout_ClearsCookie(t *testing.T) {
	d := newAuthDeps()
	d.refresh.getResp = &models.RefreshToken{ID: uuid.New(), UserID: uuid.New()}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	r.AddCookie(&http.Cookie{Name: "refresh_token", Value: "rt"})

	err := d.build().Logout(context.Background(), w, r)

	require.NoError(t, err)
	for _, c := range w.Result().Cookies() {
		if c.Name == "refresh_token" {
			assert.LessOrEqual(t, c.MaxAge, 0)
		}
	}
}

func TestAuthService_Logout_NoCookieIsOK(t *testing.T) {
	d := newAuthDeps()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)

	err := d.build().Logout(context.Background(), w, r)

	require.NoError(t, err)
}

// ── ForgotPassword ────────────────────────────────────────────────────────────

func TestAuthService_ForgotPassword_KnownEmail(t *testing.T) {
	d := newAuthDeps()
	d.user.getByEmailResp = sampleActiveUser()
	d.tokens.createTokenVal = "raw"

	resp, err := d.build().ForgotPassword(context.Background(), &params.ForgotPasswordRequest{Email: "u@e.com"})

	require.NoError(t, err)
	assert.NotEmpty(t, resp.Message)
}

func TestAuthService_ForgotPassword_UnknownEmail_GenericMessage(t *testing.T) {
	d := newAuthDeps()
	d.user.getByEmailErr = repository.ErrUserNotFound

	resp, err := d.build().ForgotPassword(context.Background(), &params.ForgotPasswordRequest{Email: "ghost@e.com"})

	require.NoError(t, err)
	assert.NotEmpty(t, resp.Message)
}

func TestAuthService_ForgotPassword_TokenCreationFails_GenericMessage(t *testing.T) {
	d := newAuthDeps()
	d.user.getByEmailResp = sampleActiveUser()
	d.tokens.createTokenErr = errors.New("db error")

	resp, err := d.build().ForgotPassword(context.Background(), &params.ForgotPasswordRequest{Email: "u@e.com"})

	require.NoError(t, err)
	assert.NotEmpty(t, resp.Message)
}

// ── ValidateResetToken ───────────────────────────────────────────────────────

func TestAuthService_ValidateResetToken_Valid(t *testing.T) {
	d := newAuthDeps()
	d.tokens.validateResp = &models.UserToken{TokenType: service.TokenTypePasswordReset}

	err := d.build().ValidateResetToken(context.Background(), "raw")

	require.NoError(t, err)
}

func TestAuthService_ValidateResetToken_Invalid(t *testing.T) {
	d := newAuthDeps()
	d.tokens.validateErr = service.ErrTokenInvalid

	err := d.build().ValidateResetToken(context.Background(), "bad")

	require.ErrorIs(t, err, service.ErrInvalidResetToken)
}

// ── ResetPassword ────────────────────────────────────────────────────────────

func TestAuthService_ResetPassword_ValidToken(t *testing.T) {
	d := newAuthDeps()
	d.tokens.redeemResp = &models.UserToken{UserID: uuid.New(), TokenType: service.TokenTypePasswordReset}

	err := d.build().ResetPassword(context.Background(), &params.ResetPasswordRequest{Token: "raw", NewPassword: "NewSecret1!"})

	require.NoError(t, err)
}

func TestAuthService_ResetPassword_InvalidToken(t *testing.T) {
	d := newAuthDeps()
	d.tokens.redeemErr = service.ErrTokenInvalid

	err := d.build().ResetPassword(context.Background(), &params.ResetPasswordRequest{Token: "bad", NewPassword: "NewSecret1!"})

	require.ErrorIs(t, err, service.ErrInvalidResetToken)
}

func TestAuthService_ResetPassword_UpdateFails(t *testing.T) {
	d := newAuthDeps()
	d.tokens.redeemResp = &models.UserToken{UserID: uuid.New(), TokenType: service.TokenTypePasswordReset}
	d.user.updatePwErr = errors.New("db error")

	err := d.build().ResetPassword(context.Background(), &params.ResetPasswordRequest{Token: "raw", NewPassword: "NewSecret1!"})

	require.Error(t, err)
}

// ── ChangePassword ───────────────────────────────────────────────────────────

func TestAuthService_ChangePassword_Success(t *testing.T) {
	d := newAuthDeps()

	err := d.build().ChangePassword(context.Background(), uuid.New().String(), &params.ChangePasswordRequest{
		CurrentPassword: "Secret1!",
		NewPassword:     "NewSecret1!",
	})

	require.NoError(t, err)
}

func TestAuthService_ChangePassword_WrongCurrentPassword(t *testing.T) {
	d := newAuthDeps()
	d.user.verifyPwErr = service.ErrInvalidPassword

	err := d.build().ChangePassword(context.Background(), uuid.New().String(), &params.ChangePasswordRequest{
		CurrentPassword: "wrong",
		NewPassword:     "NewSecret1!",
	})

	require.ErrorIs(t, err, service.ErrCurrentPasswordIncorrect)
}

func TestAuthService_ChangePassword_InvalidUserID(t *testing.T) {
	d := newAuthDeps()

	err := d.build().ChangePassword(context.Background(), "not-a-uuid", &params.ChangePasswordRequest{
		CurrentPassword: "Secret1!",
		NewPassword:     "NewSecret1!",
	})

	require.ErrorIs(t, err, repository.ErrUserNotFound)
}

func TestAuthService_ChangePassword_UserNotFound(t *testing.T) {
	d := newAuthDeps()
	d.user.verifyPwErr = repository.ErrUserNotFound

	err := d.build().ChangePassword(context.Background(), uuid.New().String(), &params.ChangePasswordRequest{
		CurrentPassword: "Secret1!",
		NewPassword:     "NewSecret1!",
	})

	require.ErrorIs(t, err, repository.ErrUserNotFound)
}

// ── VerifyEmail ──────────────────────────────────────────────────────────────

func TestAuthService_VerifyEmail_Valid(t *testing.T) {
	d := newAuthDeps()
	d.tokens.redeemResp = &models.UserToken{UserID: uuid.New(), TokenType: service.TokenTypeEmailVerification}

	err := d.build().VerifyEmail(context.Background(), "raw")

	require.NoError(t, err)
}

func TestAuthService_VerifyEmail_InvalidToken(t *testing.T) {
	d := newAuthDeps()
	d.tokens.redeemErr = service.ErrTokenInvalid

	err := d.build().VerifyEmail(context.Background(), "bad")

	require.ErrorIs(t, err, service.ErrInvalidVerificationToken)
}
