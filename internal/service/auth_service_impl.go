package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/base_go_lang/backend/pkg/utils/token"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const refreshTokenCookieName = "refresh_token"

// authServiceImpl is a composite service that owns both UserRepo and
// RefreshTokenRepo so it can write to both tables within a single transaction.
type authServiceImpl struct {
	userRepo      repository.UserRepo
	rtRepo        repository.RefreshTokenRepo
	jwtSecret     []byte
	accessExpiry  int // minutes
	refreshExpiry int // minutes
}

// NewAuthService returns an AuthService.
// jwtSecret is the raw HMAC-SHA256 signing key — obtain it via config.MustJWTSecret()
// so it is never stored in a serialisable struct or logged.
func NewAuthService(
	userRepo repository.UserRepo,
	rtRepo repository.RefreshTokenRepo,
	jwtSecret []byte,
	accessExpiryMinutes int,
	refreshExpiryMinutes int,
) AuthService {
	return &authServiceImpl{
		userRepo:      userRepo,
		rtRepo:        rtRepo,
		jwtSecret:     jwtSecret,
		accessExpiry:  accessExpiryMinutes,
		refreshExpiry: refreshExpiryMinutes,
	}
}

// Name satisfies InitializableService.
func (s *authServiceImpl) Name() string { return AUTH_SERVICE }

// Init satisfies InitializableService. No cross-service dependencies.
func (s *authServiceImpl) Init(_ *ServiceRegistry) {}

// ── Login ─────────────────────────────────────────────────────────────────────

func (s *authServiceImpl) Login(ctx context.Context, req *params.LoginRequest, w http.ResponseWriter, r *http.Request) (*params.LoginResponse, error) {
	user, err := s.userRepo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			// Do not reveal whether email exists.
			return nil, ErrInvalidCredentials
		}
		logger.Log.Errorf("authServiceImpl -> Login: user lookup failed: %v", err)
		return nil, fmt.Errorf("authServiceImpl -> Login: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		_ = s.userRepo.IncrementFailedLoginAttempts(ctx, user.ID)
		return nil, ErrInvalidCredentials
	}

	if user.Status != "active" {
		return nil, ErrUserInactive
	}
	if user.LockedUntil != nil && time.Now().Before(*user.LockedUntil) {
		return nil, ErrUserLocked
	}

	// Issue access token.
	accessToken, err := s.signAccessToken(user.ID)
	if err != nil {
		logger.Log.Errorf("authServiceImpl -> Login: sign token failed: %v", err)
		return nil, fmt.Errorf("authServiceImpl -> Login: %w", err)
	}

	// Issue refresh token and store hash. Update last_login_at in same logical operation.
	rawRT, err := s.issueRefreshToken(ctx, user, r)
	if err != nil {
		logger.Log.Errorf("authServiceImpl -> Login: issue refresh token failed: %v", err)
		return nil, fmt.Errorf("authServiceImpl -> Login: %w", err)
	}

	s.setRefreshCookie(w, rawRT)
	logger.Log.Infof("authServiceImpl -> Login: user %s logged in", user.ID)
	return &params.LoginResponse{
		AccessToken: accessToken,
		ExpiresIn:   s.accessExpiry * 60,
	}, nil
}

// ── Refresh ───────────────────────────────────────────────────────────────────

func (s *authServiceImpl) Refresh(ctx context.Context, w http.ResponseWriter, r *http.Request) (*params.LoginResponse, error) {
	cookie, err := r.Cookie(refreshTokenCookieName)
	if err != nil {
		return nil, ErrRefreshTokenMissing
	}

	rawRT := cookie.Value
	hash := token.SHA256Hex(rawRT)

	rt, err := s.rtRepo.GetRefreshTokenByHash(ctx, hash)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}
	if rt.RevokedAt != nil {
		return nil, ErrInvalidRefreshToken
	}
	if time.Now().After(rt.ExpiresAt) {
		return nil, ErrInvalidRefreshToken
	}

	user, err := s.userRepo.GetUserByID(ctx, rt.UserID)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}
	if user.Status != "active" {
		return nil, ErrUserInactive
	}

	// Rotate: revoke old, issue new.
	if err := s.rtRepo.RevokeRefreshToken(ctx, rt.ID); err != nil {
		logger.Log.Errorf("authServiceImpl -> Refresh: revoke old token failed: %v", err)
		return nil, fmt.Errorf("authServiceImpl -> Refresh: %w", err)
	}

	newRawRT, err := s.issueRefreshToken(ctx, user, r)
	if err != nil {
		logger.Log.Errorf("authServiceImpl -> Refresh: issue new token failed: %v", err)
		return nil, fmt.Errorf("authServiceImpl -> Refresh: %w", err)
	}

	accessToken, err := s.signAccessToken(user.ID)
	if err != nil {
		logger.Log.Errorf("authServiceImpl -> Refresh: sign access token failed: %v", err)
		return nil, fmt.Errorf("authServiceImpl -> Refresh: %w", err)
	}

	s.setRefreshCookie(w, newRawRT)
	logger.Log.Debugf("authServiceImpl -> Refresh: token rotated for user %s", user.ID)
	return &params.LoginResponse{
		AccessToken: accessToken,
		ExpiresIn:   s.accessExpiry * 60,
	}, nil
}

// ── Logout ────────────────────────────────────────────────────────────────────

func (s *authServiceImpl) Logout(ctx context.Context, w http.ResponseWriter, r *http.Request) error {
	cookie, err := r.Cookie(refreshTokenCookieName)
	if err != nil {
		// No cookie — already logged out; treat as success.
		s.clearRefreshCookie(w)
		return nil
	}

	hash := token.SHA256Hex(cookie.Value)
	rt, err := s.rtRepo.GetRefreshTokenByHash(ctx, hash)
	if err == nil {
		if revokeErr := s.rtRepo.RevokeRefreshToken(ctx, rt.ID); revokeErr != nil {
			logger.Log.Warnf("authServiceImpl -> Logout: revoke failed: %v", revokeErr)
		}
	}

	s.clearRefreshCookie(w)
	logger.Log.Infof("authServiceImpl -> Logout: user logged out")
	return nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func (s *authServiceImpl) signAccessToken(userID uuid.UUID) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":  userID.String(),
		"iat":  now.Unix(),
		"exp":  now.Add(time.Duration(s.accessExpiry) * time.Minute).Unix(),
		"type": "access",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("signAccessToken: %w", err)
	}
	return signed, nil
}

func (s *authServiceImpl) issueRefreshToken(ctx context.Context, user *models.User, r *http.Request) (string, error) {
	raw, err := token.GenerateRandom(32)
	if err != nil {
		return "", fmt.Errorf("issueRefreshToken: %w", err)
	}

	rt := &models.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: token.SHA256Hex(raw),
		ExpiresAt: time.Now().Add(time.Duration(s.refreshExpiry) * time.Minute),
	}
	ua := r.Header.Get("User-Agent")
	if ua != "" {
		rt.UserAgent = &ua
	}
	ip := r.RemoteAddr
	if ip != "" {
		rt.IPAddress = &ip
	}

	if err := s.rtRepo.CreateRefreshToken(ctx, rt); err != nil {
		return "", fmt.Errorf("issueRefreshToken: %w", err)
	}

	// Update login success counters (non-fatal if it fails).
	if err := s.userRepo.UpdateLoginSuccess(ctx, user.ID); err != nil {
		logger.Log.Warnf("authServiceImpl -> issueRefreshToken: UpdateLoginSuccess failed: %v", err)
	}

	return raw, nil
}

func (s *authServiceImpl) setRefreshCookie(w http.ResponseWriter, rawToken string) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshTokenCookieName,
		Value:    rawToken,
		Path:     "/auth/refresh",
		MaxAge:   s.refreshExpiry * 60,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *authServiceImpl) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshTokenCookieName,
		Value:    "",
		Path:     "/auth/refresh",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

// ── Sentinel errors ───────────────────────────────────────────────────────────

var (
	ErrInvalidCredentials  = errors.New("invalid email or password")
	ErrUserInactive        = errors.New("user account is not active")
	ErrUserLocked          = errors.New("user account is temporarily locked")
	ErrRefreshTokenMissing = errors.New("refresh token cookie not present")
	ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
)
