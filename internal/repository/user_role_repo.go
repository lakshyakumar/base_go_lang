package repository

import (
	"context"
	"errors"

	"github.com/base_go_lang/backend/internal/models"
	"github.com/google/uuid"
)

// Sentinel errors for the user_role domain.
var (
	ErrUserRoleExists   = errors.New("user already has this role")
	ErrUserRoleNotFound = errors.New("user does not have this role")
)

// UserRoleRepo defines data-access operations for the user↔role join.
type UserRoleRepo interface {
	// AssignRole inserts a user_roles row. Returns ErrUserRoleExists on duplicate.
	AssignRole(ctx context.Context, userRole *models.UserRole) error

	// RevokeRole deletes the binding between a user and a role.
	// Returns ErrUserRoleNotFound if no row matched.
	RevokeRole(ctx context.Context, userID, roleID uuid.UUID) error

	// GetRolesByUserID returns every role currently assigned to the user,
	// regardless of the role's enabled flag. Filtering by enabled is the caller's job.
	GetRolesByUserID(ctx context.Context, userID uuid.UUID) ([]models.Role, error)

	// GetEnabledRoleSlugsByUserID returns only slugs of enabled roles assigned to the user.
	// This is the hot path for JWT issuance and permission resolution.
	GetEnabledRoleSlugsByUserID(ctx context.Context, userID uuid.UUID) ([]string, error)

	// GetEnabledRoleIDsByUserID returns IDs of enabled roles assigned to the user.
	GetEnabledRoleIDsByUserID(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)

	// GetUserIDsByRoleID returns all user IDs currently assigned to the given role.
	// Used to bulk-invalidate the permission cache when a role's permissions change.
	GetUserIDsByRoleID(ctx context.Context, roleID uuid.UUID) ([]uuid.UUID, error)
}
