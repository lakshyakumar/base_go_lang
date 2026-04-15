package repository

import (
	"context"
	"errors"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/google/uuid"
)

// Sentinel errors for the user domain.
var (
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("email already exists")
)

// UserRepo defines data-access operations for the user domain.
type UserRepo interface {
	// CreateUser inserts a new user row. Returns ErrEmailAlreadyExists on duplicate email.
	CreateUser(ctx context.Context, user *models.User) error

	// GetUserByID returns the user with the given ID.
	// Returns ErrUserNotFound when no live (non-deleted) user matches.
	GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error)

	// GetUserByEmail returns the live user with the given email.
	// Returns ErrUserNotFound when absent.
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)

	// GetUsers returns a paginated, filtered slice of live users and the total count.
	GetUsers(ctx context.Context, p params.PaginationConditions) ([]models.User, int64, error)

	// UpdateUser applies first_name, last_name, phone, timezone, and updated_at
	// for the given user ID.
	UpdateUser(ctx context.Context, user *models.User) error

	// SoftDeleteUser sets deleted_at = NOW() and status = 'deleted' for the user.
	// Returns ErrUserNotFound when no live user matches.
	SoftDeleteUser(ctx context.Context, id uuid.UUID) error

	// UpdateLoginSuccess sets last_login_at = NOW() and resets failed_login_attempts.
	UpdateLoginSuccess(ctx context.Context, id uuid.UUID) error

	// IncrementFailedLoginAttempts increments the failed_login_attempts counter.
	IncrementFailedLoginAttempts(ctx context.Context, id uuid.UUID) error

	// UpdatePasswordHash replaces the password_hash for the given user.
	UpdatePasswordHash(ctx context.Context, id uuid.UUID, passwordHash string) error

	// VerifyUserEmail sets email_status = 'verified' for the given user.
	// Returns ErrUserNotFound when no live user matches.
	VerifyUserEmail(ctx context.Context, id uuid.UUID) error

	// CountUsers returns the count of live (non-deleted) users.
	// Used by RoleService to decide whether the next signup is the very first
	// user (gets SuperAdmin) vs. a subsequent one (gets Merchant).
	CountUsers(ctx context.Context) (int64, error)
}
