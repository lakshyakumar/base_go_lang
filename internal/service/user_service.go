package service

import (
	"context"
	"errors"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/google/uuid"
)

// Sentinel errors returned by UserService.
var (
	ErrInvalidPassword = errors.New("password is incorrect")
	ErrUserDeactivated = errors.New("user account is not active")
	ErrUserTempLocked  = errors.New("user account is temporarily locked")
)

// UserService manages CRUD and credential operations for the user domain.
// It owns all reads/writes to the user record so other services don't need
// direct access to UserRepo or to the password hash.
type UserService interface {
	// CreateUser registers a new user. Returns ErrEmailAlreadyExists on duplicate.
	// Also generates an email verification token and sends it via email.
	CreateUser(ctx context.Context, req *params.CreateUserRequest) (*params.CreateUserResponse, error)

	// GetUser returns the live user with the given UUID string.
	// Returns ErrUserNotFound for missing or soft-deleted users.
	GetUser(ctx context.Context, id string) (*params.UserResponse, error)

	// GetUserByEmail returns a safe user view (no password hash) by email.
	// Returns ErrUserNotFound when absent.
	GetUserByEmail(ctx context.Context, email string) (*params.UserResponse, error)

	// GetUsers returns a paginated, filtered list of live users.
	GetUsers(ctx context.Context, p params.PaginationConditions) (*params.GetUsersResponse, error)

	// UpdateUser applies updatable fields (first_name, last_name, phone, timezone).
	UpdateUser(ctx context.Context, id string, req *params.UpdateUserRequest) (*params.UserResponse, error)

	// DeleteUser soft-deletes the user (sets deleted_at, status=deleted).
	DeleteUser(ctx context.Context, id string) error

	// ── Auth-flow operations (used by AuthService) ──────────────────────────────

	// ValidateCredentials checks email + password and returns the userID on success.
	// Returns ErrInvalidPassword on bad credentials, ErrUserDeactivated when status != active,
	// or ErrUserTempLocked when locked_until is in the future. Increments the failed-attempt
	// counter on bad password so it is not the caller's responsibility.
	ValidateCredentials(ctx context.Context, email, password string) (uuid.UUID, error)

	// VerifyPassword returns nil if the password matches the user's stored hash,
	// ErrInvalidPassword otherwise.
	VerifyPassword(ctx context.Context, userID uuid.UUID, password string) error

	// UpdatePassword hashes the new password and persists it.
	UpdatePassword(ctx context.Context, userID uuid.UUID, newPassword string) error

	// MarkEmailVerified sets email_status = 'verified' for the user.
	MarkEmailVerified(ctx context.Context, userID uuid.UUID) error

	// RecordSuccessfulLogin updates last_login_at and resets failed_login_attempts.
	RecordSuccessfulLogin(ctx context.Context, userID uuid.UUID) error
}
