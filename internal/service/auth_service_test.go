package service_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/base_go_lang/backend/pkg/utils/token"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

// ── fakes ─────────────────────────────────────────────────────────────────────

type fakeRefreshTokenRepo struct {
	token     *models.RefreshToken
	createErr error
	getErr    error
	revokeErr error
}

func (f *fakeRefreshTokenRepo) CreateRefreshToken(_ context.Context, t *models.RefreshToken) error {
	if f.createErr != nil {
		return f.createErr
	}
	t.CreatedAt = time.Now()
	return nil
}
func (f *fakeRefreshTokenRepo) GetRefreshTokenByHash(_ context.Context, _ string) (*models.RefreshToken, error) {
	return f.token, f.getErr
}
func (f *fakeRefreshTokenRepo) RevokeRefreshToken(_ context.Context, _ uuid.UUID) error {
	return f.revokeErr
}
func (f *fakeRefreshTokenRepo) RevokeAllUserRefreshTokens(_ context.Context, _ uuid.UUID) error {
	return nil
}
func (f *fakeRefreshTokenRepo) DeleteExpiredRefreshTokens(_ context.Context) error { return nil }

// ── helpers ───────────────────────────────────────────────────────────────────

func newAuthService(ur *fakeUserRepo, rr *fakeRefreshTokenRepo) service.AuthService {
	return service.NewAuthService(ur, rr, []byte("test-secret-key"), 60, 10080)
}

func hashedPassword(t *testing.T, raw string) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(raw), 4) // low cost for test speed
	require.NoError(t, err)
	return string(h)
}

func activeUser(t *testing.T) *models.User {
	t.Helper()
	u := &models.User{
		BaseModel:    models.NewBaseModel(),
		Email:        "user@example.com",
		PasswordHash: hashedPassword(t, "Secret1!"),
		Status:       "active",
	}
	u.BaseModel.CreatedAt = time.Now()
	u.BaseModel.UpdatedAt = time.Now()
	return u
}

func loginRequest(email, password string) *params.LoginRequest {
	return &params.LoginRequest{Email: email, Password: password}
}

func doLogin(t *testing.T, svc service.AuthService, email, password string) (*params.LoginResponse, *httptest.ResponseRecorder, error) {
	t.Helper()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	resp, err := svc.Login(context.Background(), loginRequest(email, password), w, r)
	return resp, w, err
}

// ── Login ─────────────────────────────────────────────────────────────────────

func TestAuthService_Login_Success(t *testing.T) {
	u := activeUser(t)
	svc := newAuthService(&fakeUserRepo{getByEmail: u}, &fakeRefreshTokenRepo{})

	resp, w, err := doLogin(t, svc, "user@example.com", "Secret1!")

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.NotEmpty(t, resp.AccessToken)
	assert.Equal(t, 3600, resp.ExpiresIn)

	var rtCookie *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == "refresh_token" {
			rtCookie = c
		}
	}
	require.NotNil(t, rtCookie, "refresh_token cookie should be set")
	assert.True(t, rtCookie.HttpOnly)
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	u := activeUser(t)
	svc := newAuthService(&fakeUserRepo{getByEmail: u}, &fakeRefreshTokenRepo{})

	_, _, err := doLogin(t, svc, "user@example.com", "WrongPass1!")

	require.Error(t, err)
	assert.ErrorIs(t, err, service.ErrInvalidCredentials)
}

func TestAuthService_Login_UserNotFound(t *testing.T) {
	svc := newAuthService(&fakeUserRepo{getEmailErr: repository.ErrUserNotFound}, &fakeRefreshTokenRepo{})

	_, _, err := doLogin(t, svc, "ghost@example.com", "Secret1!")

	require.Error(t, err)
	assert.ErrorIs(t, err, service.ErrInvalidCredentials)
}

func TestAuthService_Login_InactiveUser(t *testing.T) {
	u := activeUser(t)
	u.Status = "inactive"
	svc := newAuthService(&fakeUserRepo{getByEmail: u}, &fakeRefreshTokenRepo{})

	_, _, err := doLogin(t, svc, "user@example.com", "Secret1!")

	require.Error(t, err)
	assert.ErrorIs(t, err, service.ErrUserInactive)
}

func TestAuthService_Login_LockedUser(t *testing.T) {
	u := activeUser(t)
	future := time.Now().Add(time.Hour)
	u.LockedUntil = &future
	svc := newAuthService(&fakeUserRepo{getByEmail: u}, &fakeRefreshTokenRepo{})

	_, _, err := doLogin(t, svc, "user@example.com", "Secret1!")

	require.Error(t, err)
	assert.ErrorIs(t, err, service.ErrUserLocked)
}

// ── Refresh ───────────────────────────────────────────────────────────────────

func TestAuthService_Refresh_NoCookie(t *testing.T) {
	svc := newAuthService(&fakeUserRepo{}, &fakeRefreshTokenRepo{})

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)

	_, err := svc.Refresh(context.Background(), w, r)

	require.Error(t, err)
	assert.ErrorIs(t, err, service.ErrRefreshTokenMissing)
}

func TestAuthService_Refresh_TokenNotFound(t *testing.T) {
	svc := newAuthService(
		&fakeUserRepo{},
		&fakeRefreshTokenRepo{getErr: repository.ErrRefreshTokenNotFound},
	)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	r.AddCookie(&http.Cookie{Name: "refresh_token", Value: "bogus"})

	_, err := svc.Refresh(context.Background(), w, r)

	require.Error(t, err)
	assert.ErrorIs(t, err, service.ErrInvalidRefreshToken)
}

func TestAuthService_Refresh_ValidToken_RotatesAndReturnsAccessToken(t *testing.T) {
	u := activeUser(t)
	raw := "valid-raw-token-value"
	rt := &models.RefreshToken{
		ID:        uuid.New(),
		UserID:    u.ID,
		TokenHash: token.SHA256Hex(raw),
		ExpiresAt: time.Now().Add(time.Hour),
	}

	svc := newAuthService(
		&fakeUserRepo{user: u},
		&fakeRefreshTokenRepo{token: rt},
	)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	r.AddCookie(&http.Cookie{Name: "refresh_token", Value: raw})

	resp, err := svc.Refresh(context.Background(), w, r)

	require.NoError(t, err)
	assert.NotEmpty(t, resp.AccessToken)

	var found bool
	for _, c := range w.Result().Cookies() {
		if c.Name == "refresh_token" {
			found = true
		}
	}
	assert.True(t, found, "rotated refresh_token cookie should be set")
}

func TestAuthService_Refresh_RevokedToken(t *testing.T) {
	raw := "revoked-token"
	revokedAt := time.Now().Add(-time.Minute)
	rt := &models.RefreshToken{
		ID:        uuid.New(),
		TokenHash: token.SHA256Hex(raw),
		ExpiresAt: time.Now().Add(time.Hour),
		RevokedAt: &revokedAt,
	}

	svc := newAuthService(&fakeUserRepo{}, &fakeRefreshTokenRepo{token: rt})

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	r.AddCookie(&http.Cookie{Name: "refresh_token", Value: raw})

	_, err := svc.Refresh(context.Background(), w, r)

	require.Error(t, err)
	assert.ErrorIs(t, err, service.ErrInvalidRefreshToken)
}

// ── Logout ────────────────────────────────────────────────────────────────────

func TestAuthService_Logout_ClearsCookie(t *testing.T) {
	raw := "some-raw-token"
	rt := &models.RefreshToken{ID: uuid.New(), UserID: uuid.New(), ExpiresAt: time.Now().Add(time.Hour)}
	svc := newAuthService(&fakeUserRepo{}, &fakeRefreshTokenRepo{token: rt})

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	r.AddCookie(&http.Cookie{Name: "refresh_token", Value: raw})

	err := svc.Logout(context.Background(), w, r)

	require.NoError(t, err)
	for _, c := range w.Result().Cookies() {
		if c.Name == "refresh_token" {
			assert.LessOrEqual(t, c.MaxAge, 0, "refresh_token cookie should be cleared")
		}
	}
}

func TestAuthService_Logout_NoCookieIsOK(t *testing.T) {
	svc := newAuthService(&fakeUserRepo{}, &fakeRefreshTokenRepo{})

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)

	err := svc.Logout(context.Background(), w, r)

	require.NoError(t, err)
}
