package repository

import (
	"context"

	"github.com/base_go_lang/backend/internal/models"
	"github.com/google/uuid"
)

// RolePermissionRepo defines data-access operations for the role↔permission join.
type RolePermissionRepo interface {
	// ReplaceRolePermissions atomically sets the permission list for a role.
	// Existing rows not in permissionIDs are removed; missing rows are inserted.
	ReplaceRolePermissions(ctx context.Context, roleID uuid.UUID, permissionIDs []uuid.UUID) error

	// GetPermissionsByRoleIDs returns every permission row referenced by any of
	// the given role IDs, de-duplicated. Used by PermissionService to compute
	// the union across a user's roles.
	GetPermissionsByRoleIDs(ctx context.Context, roleIDs []uuid.UUID) ([]models.Permission, error)

	// GetPermissionIDsByRoleID returns just the permission IDs bound to a role —
	// used when serialising a single role to the API.
	GetPermissionIDsByRoleID(ctx context.Context, roleID uuid.UUID) ([]uuid.UUID, error)
}
