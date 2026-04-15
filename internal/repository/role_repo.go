package repository

import (
	"context"
	"errors"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/google/uuid"
)

// Sentinel errors for the role domain.
var (
	ErrRoleNotFound   = errors.New("role not found")
	ErrRoleSlugExists = errors.New("role slug already exists")
	ErrRoleIsSystem   = errors.New("cannot modify or delete a system role")
)

// RoleRepo defines data-access operations for the roles table.
type RoleRepo interface {
	// CreateRole inserts a new role row. Returns ErrRoleSlugExists on duplicate slug.
	CreateRole(ctx context.Context, role *models.Role) error

	// GetRoleByID returns the role with the given UUID.
	// Returns ErrRoleNotFound when absent.
	GetRoleByID(ctx context.Context, id uuid.UUID) (*models.Role, error)

	// GetRoleBySlug returns the role with the given slug.
	// Returns ErrRoleNotFound when absent.
	GetRoleBySlug(ctx context.Context, slug string) (*models.Role, error)

	// GetRoles returns a paginated list of roles plus the total count.
	GetRoles(ctx context.Context, p params.PaginationConditions) ([]models.Role, int64, error)

	// UpdateRole updates the mutable fields (name, description).
	UpdateRole(ctx context.Context, role *models.Role) error

	// SetRoleEnabled toggles the enabled flag.
	SetRoleEnabled(ctx context.Context, id uuid.UUID, enabled bool) error

	// DeleteRole removes the role. Cascade deletes role_permissions + user_roles.
	// Returns ErrRoleNotFound if no row matched.
	DeleteRole(ctx context.Context, id uuid.UUID) error
}
