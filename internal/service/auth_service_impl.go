package service

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const refreshTokenCookieName = "refresh_token"

// authServiceImpl orchestrates auth flows by composing three other services:
// UserService (credential checks, user state), UserTokenService (one-shot tokens
// for OTP / email verify / password reset), and RefreshTokenService (long-lived
// session tokens). It does NOT own any repositories directly.
type authServiceImpl struct {
	userService       UserService
	userTokenService  UserTokenService
	refreshService    RefreshTokenService
	emailService      EmailService
	permissionService PermissionService
	jwtSecret         []byte
	accessExpiry      int // minutes
	refreshExpiry     int // minutes
}

// NewAuthService returns an AuthService.
// jwtSecret is the raw HMAC-SHA256 signing key — obtain via config.MustJWTSecret().
func NewAuthService(
	userService UserService,
	userTokenService UserTokenService,
	refreshService RefreshTokenService,
	emailService EmailService,
	permissionService PermissionService,
	jwtSecret []byte,
	accessExpiryMinutes int,
	refreshExpiryMinutes int,
) AuthService {
	return &authServiceImpl{
		userService:       userService,
		userTokenService:  userTokenService,
		refreshService:    refreshService,
		emailService:      emailService,
		permissionService: permissionService,
		jwtSecret:         jwtSecret,
		accessExpiry:      accessExpiryMinutes,
		refreshExpiry:     refreshExpiryMinutes,
	}
}

// Name satisfies InitializableService.
func (s *authServiceImpl) Name() string { return AUTH_SERVICE }

// Init satisfies InitializableService. Cross-service deps are constructor-injected.
func (s *authServiceImpl) Init(_ *ServiceRegistry) {}

// ── Login (step 1: validate credentials, send OTP) ──────────────────────────

func (s *authServiceImpl) Login(ctx context.Context, req *params.LoginRequest) (*params.LoginOTPResponse, error) {
	userID, err := s.userService.ValidateCredentials(ctx, req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidPassword):
			return nil, ErrInvalidCredentials
		case errors.Is(err, ErrUserDeactivated):
			return nil, ErrUserInactive
		case errors.Is(err, ErrUserTempLocked):
			return nil, ErrUserLocked
		default:
			return nil, fmt.Errorf("authServiceImpl -> Login: %w", err)
		}
	}

	otp, err := s.userTokenService.CreateOTP(ctx, userID, TokenTypeTwoFAOTP, 5)
	if err != nil {
		logger.Log.Errorf("authServiceImpl -> Login: OTP generation failed: %v", err)
		return nil, fmt.Errorf("authServiceImpl -> Login: %w", err)
	}

	user, err := s.userService.GetUser(ctx, userID.String())
	if err != nil {
		return nil, fmt.Errorf("authServiceImpl -> Login: %w", err)
	}

	if err := s.emailService.SendLoginOTPEmail(ctx, user.Email, otp); err != nil {
		logger.Log.Errorf("authServiceImpl -> Login: OTP email failed for %s: %v", userID, err)
		return nil, fmt.Errorf("authServiceImpl -> Login: failed to send OTP: %w", err)
	}

	logger.Log.Infof("authServiceImpl -> Login: OTP sent to user %s", userID)
	return &params.LoginOTPResponse{
		Message: "a verification code has been sent to your email",
	}, nil
}

// ── VerifyLoginOTP (step 2: redeem OTP, issue tokens) ───────────────────────

func (s *authServiceImpl) VerifyLoginOTP(ctx context.Context, req *params.VerifyLoginOTPRequest, w http.ResponseWriter, r *http.Request) (*params.LoginResponse, error) {
	user, err := s.userService.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, ErrInvalidOTP
	}

	t, err := s.userTokenService.RedeemToken(ctx, req.OTP, TokenTypeTwoFAOTP)
	if err != nil {
		return nil, ErrInvalidOTP
	}

	uid, err := uuid.Parse(user.ID)
	if err != nil || t.UserID != uid {
		return nil, ErrInvalidOTP
	}

	if err := s.userService.RecordSuccessfulLogin(ctx, uid); err != nil {
		logger.Log.Warnf("authServiceImpl -> VerifyLoginOTP: RecordSuccessfulLogin failed: %v", err)
	}

	return s.issueTokenPair(ctx, w, r, uid)
}

// ── Refresh ───────────────────────────────────────────────────────────────────

func (s *authServiceImpl) Refresh(ctx context.Context, w http.ResponseWriter, r *http.Request) (*params.LoginResponse, error) {
	cookie, err := r.Cookie(refreshTokenCookieName)
	if err != nil {
		return nil, ErrRefreshTokenMissing
	}

	rt, err := s.refreshService.GetByRawToken(ctx, cookie.Value)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}

	user, err := s.userService.GetUser(ctx, rt.UserID.String())
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}
	if user.Status != "active" {
		return nil, ErrUserInactive
	}

	// Rotate: revoke old, issue new in the next call.
	if err := s.refreshService.RevokeToken(ctx, rt.ID); err != nil {
		logger.Log.Errorf("authServiceImpl -> Refresh: revoke old token failed: %v", err)
		return nil, fmt.Errorf("authServiceImpl -> Refresh: %w", err)
	}

	return s.issueTokenPair(ctx, w, r, rt.UserID)
}

// ── Logout ────────────────────────────────────────────────────────────────────

func (s *authServiceImpl) Logout(ctx context.Context, w http.ResponseWriter, r *http.Request) error {
	cookie, err := r.Cookie(refreshTokenCookieName)
	if err != nil {
		// No cookie — already logged out; treat as success.
		s.clearRefreshCookie(w)
		return nil
	}

	if rt, err := s.refreshService.GetByRawToken(ctx, cookie.Value); err == nil {
		if revokeErr := s.refreshService.RevokeToken(ctx, rt.ID); revokeErr != nil {
			logger.Log.Warnf("authServiceImpl -> Logout: revoke failed: %v", revokeErr)
		}
	}

	s.clearRefreshCookie(w)
	logger.Log.Infof("authServiceImpl -> Logout: user logged out")
	return nil
}

// ── ForgotPassword ────────────────────────────────────────────────────────────

func (s *authServiceImpl) ForgotPassword(ctx context.Context, req *params.ForgotPasswordRequest) (*params.ForgotPasswordResponse, error) {
	const genericMsg = "if this email is registered, a reset link has been sent"

	user, err := s.userService.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			logger.Log.Debugf("authServiceImpl -> ForgotPassword: email not found: %s", req.Email)
			return &params.ForgotPasswordResponse{Message: genericMsg}, nil
		}
		logger.Log.Errorf("authServiceImpl -> ForgotPassword: lookup failed: %v", err)
		return nil, fmt.Errorf("authServiceImpl -> ForgotPassword: %w", err)
	}

	uid, err := uuid.Parse(user.ID)
	if err != nil {
		return nil, fmt.Errorf("authServiceImpl -> ForgotPassword: %w", err)
	}

	raw, err := s.userTokenService.CreateToken(ctx, uid, TokenTypePasswordReset, 30)
	if err != nil {
		logger.Log.Warnf("authServiceImpl -> ForgotPassword: token generation failed for %s: %v", user.ID, err)
		return &params.ForgotPasswordResponse{Message: genericMsg}, nil
	}

	if err := s.emailService.SendPasswordResetEmail(ctx, user.Email, raw); err != nil {
		logger.Log.Warnf("authServiceImpl -> ForgotPassword: email send failed for %s: %v", user.ID, err)
	}

	logger.Log.Infof("authServiceImpl -> ForgotPassword: reset token issued for user %s", user.ID)
	return &params.ForgotPasswordResponse{Message: genericMsg}, nil
}

// ── ValidateResetToken ────────────────────────────────────────────────────────

func (s *authServiceImpl) ValidateResetToken(ctx context.Context, rawToken string) error {
	if _, err := s.userTokenService.ValidateToken(ctx, rawToken, TokenTypePasswordReset); err != nil {
		return ErrInvalidResetToken
	}
	return nil
}

// ── ResetPassword ─────────────────────────────────────────────────────────────

func (s *authServiceImpl) ResetPassword(ctx context.Context, req *params.ResetPasswordRequest) error {
	t, err := s.userTokenService.RedeemToken(ctx, req.Token, TokenTypePasswordReset)
	if err != nil {
		return ErrInvalidResetToken
	}

	if err := s.userService.UpdatePassword(ctx, t.UserID, req.NewPassword); err != nil {
		logger.Log.Errorf("authServiceImpl -> ResetPassword: password update failed for user %s: %v", t.UserID, err)
		return fmt.Errorf("authServiceImpl -> ResetPassword: %w", err)
	}

	logger.Log.Infof("authServiceImpl -> ResetPassword: password reset for user %s", t.UserID)
	return nil
}

// ── ChangePassword ────────────────────────────────────────────────────────────

func (s *authServiceImpl) ChangePassword(ctx context.Context, userID string, req *params.ChangePasswordRequest) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return repository.ErrUserNotFound
	}

	if err := s.userService.VerifyPassword(ctx, uid, req.CurrentPassword); err != nil {
		if errors.Is(err, ErrInvalidPassword) {
			return ErrCurrentPasswordIncorrect
		}
		if errors.Is(err, repository.ErrUserNotFound) {
			return err
		}
		logger.Log.Errorf("authServiceImpl -> ChangePassword: %v", err)
		return fmt.Errorf("authServiceImpl -> ChangePassword: %w", err)
	}

	if err := s.userService.UpdatePassword(ctx, uid, req.NewPassword); err != nil {
		logger.Log.Errorf("authServiceImpl -> ChangePassword: %v", err)
		return fmt.Errorf("authServiceImpl -> ChangePassword: %w", err)
	}

	logger.Log.Infof("authServiceImpl -> ChangePassword: password changed for user %s", uid)
	return nil
}

// ── VerifyEmail ───────────────────────────────────────────────────────────────

func (s *authServiceImpl) VerifyEmail(ctx context.Context, rawToken string) error {
	t, err := s.userTokenService.RedeemToken(ctx, rawToken, TokenTypeEmailVerification)
	if err != nil {
		return ErrInvalidVerificationToken
	}

	if err := s.userService.MarkEmailVerified(ctx, t.UserID); err != nil {
		logger.Log.Errorf("authServiceImpl -> VerifyEmail: %v", err)
		return fmt.Errorf("authServiceImpl -> VerifyEmail: %w", err)
	}

	logger.Log.Infof("authServiceImpl -> VerifyEmail: email verified for user %s", t.UserID)
	return nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

// issueTokenPair signs an access token, creates a refresh token, sets the cookie,
// and returns the response payload. Shared by Login (step 2) and Refresh.
//
// Role slugs are fetched fresh on every call (login + refresh) so disabled
// roles drop on the next refresh, not just on the next login. This is the
// "tokens reflect current authority" guarantee.
func (s *authServiceImpl) issueTokenPair(ctx context.Context, w http.ResponseWriter, r *http.Request, userID uuid.UUID) (*params.LoginResponse, error) {
	roles, err := s.permissionService.GetRoleSlugsForUser(ctx, userID)
	if err != nil {
		logger.Log.Errorf("authServiceImpl -> issueTokenPair: fetch roles failed: %v", err)
		return nil, fmt.Errorf("authServiceImpl -> issueTokenPair: %w", err)
	}

	accessToken, err := s.signAccessToken(userID, roles)
	if err != nil {
		logger.Log.Errorf("authServiceImpl -> issueTokenPair: sign access token failed: %v", err)
		return nil, fmt.Errorf("authServiceImpl -> issueTokenPair: %w", err)
	}

	rawRT, err := s.refreshService.CreateRefreshToken(ctx, userID, s.refreshExpiry, r.Header.Get("User-Agent"), clientIP(r))
	if err != nil {
		logger.Log.Errorf("authServiceImpl -> issueTokenPair: issue refresh token failed: %v", err)
		return nil, fmt.Errorf("authServiceImpl -> issueTokenPair: %w", err)
	}

	s.setRefreshCookie(w, rawRT)
	return &params.LoginResponse{
		AccessToken: accessToken,
		ExpiresIn:   s.accessExpiry * 60,
	}, nil
}

func (s *authServiceImpl) signAccessToken(userID uuid.UUID, roles []string) (string, error) {
	now := time.Now()
	if roles == nil {
		// Always serialise as a JSON array, never null — older clients that
		// expect [] should not see a missing claim.
		roles = []string{}
	}
	claims := jwt.MapClaims{
		"sub":   userID.String(),
		"iat":   now.Unix(),
		"exp":   now.Add(time.Duration(s.accessExpiry) * time.Minute).Unix(),
		"type":  "access",
		"roles": roles,
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("signAccessToken: %w", err)
	}
	return signed, nil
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

// clientIP extracts the IP from r.RemoteAddr without the port (PostgreSQL INET column).
func clientIP(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil && host != "" {
		return host
	}
	return ""
}
