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

// roleReader is the narrow surface UserService needs from RoleService.
// Declaring a local interface (instead of importing service.RoleService) keeps
// the dependency intent obvious and lets tests stub with a small fake.
type roleReader interface {
	AssignDefaultRole(ctx context.Context, userID uuid.UUID) error
	GetRoleSlugsForUser(ctx context.Context, userID uuid.UUID) ([]string, error)
}

type userServiceImpl struct {
	repo         repository.UserRepo
	tokenRepo    repository.UserTokenRepo
	emailService EmailService
	roleReader   roleReader
}

// NewUserService returns a UserService backed by the given repositories.
// roleReader is used to (a) assign the default role on signup and (b) hydrate
// enabled role slugs on every GetUser / GetUsers response so callers don't
// need a second round-trip to display them.
func NewUserService(
	repo repository.UserRepo,
	tokenRepo repository.UserTokenRepo,
	emailService EmailService,
	rr roleReader,
) UserService {
	return &userServiceImpl{
		repo:         repo,
		tokenRepo:    tokenRepo,
		emailService: emailService,
		roleReader:   rr,
	}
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

	u := models.User{
		BaseModel:     models.NewBaseModel(),
		FirstName:     req.FirstName,
		LastName:      req.LastName,
		Email:         req.Email,
		PasswordHash:  string(hash),
		Status:        "active",
		EmailStatus:   "unverified",
		PhoneVerified: false,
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
	if err := s.emailService.SendEmailVerificationEmail(ctx, u.Email, rawToken); err != nil {
		logger.Log.Errorf("userServiceImpl -> CreateUser: verification email send failed for %s: %v", u.ID, err)
		// Roll back: remove the user that was just created.
		if delErr := s.repo.SoftDeleteUser(ctx, u.ID); delErr != nil {
			logger.Log.Errorf("userServiceImpl -> CreateUser: rollback soft-delete failed for %s: %v", u.ID, delErr)
		}
		return nil, fmt.Errorf("userServiceImpl -> CreateUser: failed to send verification email: %w", err)
	}

	// Assign the default "user" role. Same rollback contract as the email step:
	// if this fails, the half-provisioned account is removed so signup is atomic
	// from the caller's perspective.
	if err := s.roleReader.AssignDefaultRole(ctx, u.ID); err != nil {
		logger.Log.Errorf("userServiceImpl -> CreateUser: default role assignment failed for %s: %v", u.ID, err)
		if delErr := s.repo.SoftDeleteUser(ctx, u.ID); delErr != nil {
			logger.Log.Errorf("userServiceImpl -> CreateUser: rollback soft-delete failed for %s: %v", u.ID, delErr)
		}
		return nil, fmt.Errorf("userServiceImpl -> CreateUser: failed to assign default role: %w", err)
	}

	logger.Log.Infof("userServiceImpl -> CreateUser: user %s created", u.ID)
	return &params.CreateUserResponse{
		User: mapUserToResponse(&u),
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
	resp := s.buildUserResponse(ctx, u)
	return &resp, nil
}

func (s *userServiceImpl) GetUsers(ctx context.Context, p params.PaginationConditions) (*params.GetUsersResponse, error) {
	users, total, err := s.repo.GetUsers(ctx, p)
	if err != nil {
		logger.Log.Errorf("userServiceImpl -> GetUsers: %v", err)
		return nil, fmt.Errorf("userServiceImpl -> GetUsers: %w", err)
	}

	items := make([]params.UserResponse, len(users))
	for i := range users {
		// N+1 is acceptable here: GET /users is a low-traffic admin listing
		// and roles are cheap to fetch (one short query per row).
		items[i] = s.buildUserResponse(ctx, &users[i])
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

	if err := s.repo.UpdateUser(ctx, u); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, err
		}
		logger.Log.Errorf("userServiceImpl -> UpdateUser: %v", err)
		return nil, fmt.Errorf("userServiceImpl -> UpdateUser: %w", err)
	}

	logger.Log.Infof("userServiceImpl -> UpdateUser: user %s updated", uid)
	resp := s.buildUserResponse(ctx, u)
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
	resp := s.buildUserResponse(ctx, u)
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

// mapUserToResponse converts a models.User to a params.UserResponse WITHOUT
// role hydration. Callers that need roles should use buildUserResponse, which
// adds the enabled role slug slice. This split exists so request flows that
// have roles in hand (e.g. a freshly assigned default role) can inject them
// without a second DB round-trip.
func mapUserToResponse(u *models.User) params.UserResponse {
	r := params.UserResponse{
		ID:                  u.ID.String(),
		FirstName:           u.FirstName,
		LastName:            u.LastName,
		Email:               u.Email,
		Status:              u.Status,
		EmailStatus:         u.EmailStatus,
		Phone:               u.Phone,
		PhoneVerified:       u.PhoneVerified,
		FailedLoginAttempts: u.FailedLoginAttempts,
		Roles:               []string{}, // default to empty slice so JSON is always an array, never null
		CreatedAt:           u.CreatedAt.Format(time.RFC3339),
		UpdatedAt:           u.UpdatedAt.Format(time.RFC3339),
	}
	if u.LastLoginAt != nil {
		s := u.LastLoginAt.Format(time.RFC3339)
		r.LastLoginAt = &s
	}
	return r
}

// buildUserResponse maps the user model and fetches the user's enabled role
// slugs from roleReader. Role-lookup errors are logged and the response is
// returned with an empty Roles slice — a transient role-lookup failure should
// not break a user read.
func (s *userServiceImpl) buildUserResponse(ctx context.Context, u *models.User) params.UserResponse {
	r := mapUserToResponse(u)
	slugs, err := s.roleReader.GetRoleSlugsForUser(ctx, u.ID)
	if err != nil {
		logger.Log.Warnf("userServiceImpl -> buildUserResponse: role lookup failed for %s: %v", u.ID, err)
		return r
	}
	if slugs != nil {
		r.Roles = slugs
	}
	return r
}
