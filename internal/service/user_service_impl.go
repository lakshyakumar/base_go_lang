package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/base_go_lang/backend/pkg/utils/token"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

type userServiceImpl struct {
	repo      repository.UserRepo
	tokenRepo repository.UserTokenRepo
	emailSvc  EmailService
}

// NewUserService returns a UserService backed by the given repositories.
func NewUserService(repo repository.UserRepo, tokenRepo repository.UserTokenRepo, emailSvc EmailService) UserService {
	return &userServiceImpl{repo: repo, tokenRepo: tokenRepo, emailSvc: emailSvc}
}

// Name satisfies InitializableService.
func (s *userServiceImpl) Name() string { return USER_SERVICE }

// Init satisfies InitializableService. No cross-service dependencies.
func (s *userServiceImpl) Init(_ *ServiceRegistry) {}

func (s *userServiceImpl) CreateUser(ctx context.Context, req *params.CreateUserRequest) (*params.CreateUserResponse, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
	if err != nil {
		logger.Log.Errorf("userServiceImpl -> CreateUser: bcrypt failed: %v", err)
		return nil, fmt.Errorf("userServiceImpl -> CreateUser: %w", err)
	}

	tz := req.Timezone
	if tz == "" {
		tz = "UTC"
	}

	u := models.User{
		BaseModel:     models.NewBaseModel(),
		FirstName:     req.FirstName,
		LastName:      req.LastName,
		Email:         req.Email,
		PasswordHash:  string(hash),
		Status:        "active",
		Role:          "user",
		UserType:      req.UserType,
		EmailStatus:   "unverified",
		PhoneVerified: false,
		Timezone:      tz,
	}
	if req.Phone != "" {
		u.Phone = &req.Phone
	}

	if err := s.repo.CreateUser(ctx, &u); err != nil {
		if errors.Is(err, repository.ErrEmailAlreadyExists) {
			return nil, err
		}
		logger.Log.Errorf("userServiceImpl -> CreateUser: %v", err)
		return nil, fmt.Errorf("userServiceImpl -> CreateUser: %w", err)
	}

	// Generate email verification token (30-minute expiry).
	rawToken, err := s.issueVerificationToken(ctx, u.ID, 30)
	if err != nil {
		logger.Log.Errorf("userServiceImpl -> CreateUser: verification token generation failed for %s: %v", u.ID, err)
		return nil, fmt.Errorf("userServiceImpl -> CreateUser: %w", err)
	}

	// Send verification email — if delivery fails, the user must not persist.
	if err := s.emailSvc.SendEmailVerificationEmail(ctx, u.Email, rawToken); err != nil {
		logger.Log.Errorf("userServiceImpl -> CreateUser: verification email send failed for %s: %v", u.ID, err)
		// Roll back: remove the user that was just created.
		if delErr := s.repo.SoftDeleteUser(ctx, u.ID); delErr != nil {
			logger.Log.Errorf("userServiceImpl -> CreateUser: rollback soft-delete failed for %s: %v", u.ID, delErr)
		}
		return nil, fmt.Errorf("userServiceImpl -> CreateUser: failed to send verification email: %w", err)
	}

	logger.Log.Infof("userServiceImpl -> CreateUser: user %s created", u.ID)
	return &params.CreateUserResponse{
		User:              mapUserToResponse(&u),
		VerificationToken: rawToken,
	}, nil
}

func (s *userServiceImpl) GetUser(ctx context.Context, id string) (*params.UserResponse, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, repository.ErrUserNotFound
	}
	u, err := s.repo.GetUserByID(ctx, uid)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, err
		}
		logger.Log.Errorf("userServiceImpl -> GetUser: %v", err)
		return nil, fmt.Errorf("userServiceImpl -> GetUser: %w", err)
	}
	resp := mapUserToResponse(u)
	return &resp, nil
}

func (s *userServiceImpl) GetUsers(ctx context.Context, p params.PaginationConditions) (*params.GetUsersResponse, error) {
	users, total, err := s.repo.GetUsers(ctx, p)
	if err != nil {
		logger.Log.Errorf("userServiceImpl -> GetUsers: %v", err)
		return nil, fmt.Errorf("userServiceImpl -> GetUsers: %w", err)
	}

	items := make([]params.UserResponse, len(users))
	for i, u := range users {
		items[i] = mapUserToResponse(&u)
	}
	return &params.GetUsersResponse{
		Users:  items,
		Total:  total,
		Limit:  p.ResolvedLimit(),
		Offset: p.ResolvedOffset(),
	}, nil
}

func (s *userServiceImpl) UpdateUser(ctx context.Context, id string, req *params.UpdateUserRequest) (*params.UserResponse, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, repository.ErrUserNotFound
	}

	u, err := s.repo.GetUserByID(ctx, uid)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, err
		}
		logger.Log.Errorf("userServiceImpl -> UpdateUser: fetch failed: %v", err)
		return nil, fmt.Errorf("userServiceImpl -> UpdateUser: %w", err)
	}

	if req.FirstName != "" {
		u.FirstName = req.FirstName
	}
	if req.LastName != "" {
		u.LastName = req.LastName
	}
	if req.Phone != "" {
		u.Phone = &req.Phone
	}
	if req.Timezone != "" {
		u.Timezone = req.Timezone
	}

	if err := s.repo.UpdateUser(ctx, u); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, err
		}
		logger.Log.Errorf("userServiceImpl -> UpdateUser: %v", err)
		return nil, fmt.Errorf("userServiceImpl -> UpdateUser: %w", err)
	}

	logger.Log.Infof("userServiceImpl -> UpdateUser: user %s updated", uid)
	resp := mapUserToResponse(u)
	return &resp, nil
}

func (s *userServiceImpl) DeleteUser(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return repository.ErrUserNotFound
	}
	if err := s.repo.SoftDeleteUser(ctx, uid); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return err
		}
		logger.Log.Errorf("userServiceImpl -> DeleteUser: %v", err)
		return fmt.Errorf("userServiceImpl -> DeleteUser: %w", err)
	}
	logger.Log.Infof("userServiceImpl -> DeleteUser: user %s soft-deleted", uid)
	return nil
}

// ── Auth-flow operations ──────────────────────────────────────────────────────

func (s *userServiceImpl) GetUserByEmail(ctx context.Context, email string) (*params.UserResponse, error) {
	u, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, err
		}
		logger.Log.Errorf("userServiceImpl -> GetUserByEmail: %v", err)
		return nil, fmt.Errorf("userServiceImpl -> GetUserByEmail: %w", err)
	}
	resp := mapUserToResponse(u)
	return &resp, nil
}

func (s *userServiceImpl) ValidateCredentials(ctx context.Context, email, password string) (uuid.UUID, error) {
	u, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return uuid.Nil, ErrInvalidPassword
		}
		logger.Log.Errorf("userServiceImpl -> ValidateCredentials: lookup failed: %v", err)
		return uuid.Nil, fmt.Errorf("userServiceImpl -> ValidateCredentials: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		_ = s.repo.IncrementFailedLoginAttempts(ctx, u.ID)
		return uuid.Nil, ErrInvalidPassword
	}

	if u.Status != "active" {
		return uuid.Nil, ErrUserDeactivated
	}
	if u.LockedUntil != nil && time.Now().Before(*u.LockedUntil) {
		return uuid.Nil, ErrUserTempLocked
	}

	return u.ID, nil
}

func (s *userServiceImpl) VerifyPassword(ctx context.Context, userID uuid.UUID, password string) error {
	u, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return err
		}
		logger.Log.Errorf("userServiceImpl -> VerifyPassword: %v", err)
		return fmt.Errorf("userServiceImpl -> VerifyPassword: %w", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return ErrInvalidPassword
	}
	return nil
}

func (s *userServiceImpl) UpdatePassword(ctx context.Context, userID uuid.UUID, newPassword string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcryptCost)
	if err != nil {
		logger.Log.Errorf("userServiceImpl -> UpdatePassword: bcrypt failed: %v", err)
		return fmt.Errorf("userServiceImpl -> UpdatePassword: %w", err)
	}
	if err := s.repo.UpdatePasswordHash(ctx, userID, string(hash)); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return err
		}
		logger.Log.Errorf("userServiceImpl -> UpdatePassword: %v", err)
		return fmt.Errorf("userServiceImpl -> UpdatePassword: %w", err)
	}
	logger.Log.Infof("userServiceImpl -> UpdatePassword: password updated for user %s", userID)
	return nil
}

func (s *userServiceImpl) MarkEmailVerified(ctx context.Context, userID uuid.UUID) error {
	if err := s.repo.VerifyUserEmail(ctx, userID); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return err
		}
		logger.Log.Errorf("userServiceImpl -> MarkEmailVerified: %v", err)
		return fmt.Errorf("userServiceImpl -> MarkEmailVerified: %w", err)
	}
	logger.Log.Infof("userServiceImpl -> MarkEmailVerified: email verified for user %s", userID)
	return nil
}

func (s *userServiceImpl) RecordSuccessfulLogin(ctx context.Context, userID uuid.UUID) error {
	if err := s.repo.UpdateLoginSuccess(ctx, userID); err != nil {
		logger.Log.Errorf("userServiceImpl -> RecordSuccessfulLogin: %v", err)
		return fmt.Errorf("userServiceImpl -> RecordSuccessfulLogin: %w", err)
	}
	return nil
}

// issueVerificationToken creates a user_token row and returns the raw token.
func (s *userServiceImpl) issueVerificationToken(ctx context.Context, userID uuid.UUID, expiryMinutes int) (string, error) {
	raw, err := token.GenerateRandom(32)
	if err != nil {
		return "", fmt.Errorf("issueVerificationToken: %w", err)
	}
	t := &models.UserToken{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: token.SHA256Hex(raw),
		TokenType: "email_verification",
		ExpiresAt: time.Now().Add(time.Duration(expiryMinutes) * time.Minute),
	}
	if err := s.tokenRepo.CreateUserToken(ctx, t); err != nil {
		return "", fmt.Errorf("issueVerificationToken: %w", err)
	}
	return raw, nil
}

// mapUserToResponse converts a models.User to a params.UserResponse.
func mapUserToResponse(u *models.User) params.UserResponse {
	r := params.UserResponse{
		ID:                  u.ID.String(),
		FirstName:           u.FirstName,
		LastName:            u.LastName,
		Email:               u.Email,
		Status:              u.Status,
		Role:                u.Role,
		UserType:            u.UserType,
		EmailStatus:         u.EmailStatus,
		Phone:               u.Phone,
		PhoneVerified:       u.PhoneVerified,
		Timezone:            u.Timezone,
		FailedLoginAttempts: u.FailedLoginAttempts,
		CreatedAt:           u.CreatedAt.Format(time.RFC3339),
		UpdatedAt:           u.UpdatedAt.Format(time.RFC3339),
	}
	if u.LastLoginAt != nil {
		s := u.LastLoginAt.Format(time.RFC3339)
		r.LastLoginAt = &s
	}
	return r
}
