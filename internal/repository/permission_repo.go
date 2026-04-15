package repository

import (
	"context"
	"errors"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/google/uuid"
)

// Sentinel errors for the permission domain.
var (
	ErrPermissionNotFound = errors.New("permission not found")
)

// PermissionSeed is the lightweight struct used by permissions_seed.go to
// register the set of known permissions at startup.
type PermissionSeed struct {
	Resource    string
	Action      string
	Description string
}

// PermissionRepo defines data-access operations for the permissions table.
type PermissionRepo interface {
	// UpsertMany inserts any missing permission rows. Existing rows with the
	// same (resource, action) are left untouched (description is not updated —
	// changing a description should be an explicit migration).
	UpsertMany(ctx context.Context, seeds []PermissionSeed) error

	// GetPermissionByResourceAction returns a single permission row.
	// Returns ErrPermissionNotFound when absent.
	GetPermissionByResourceAction(ctx context.Context, resource, action string) (*models.Permission, error)

	// GetPermissions returns a paginated list of all permissions.
	GetPermissions(ctx context.Context, p params.PaginationConditions) ([]models.Permission, int64, error)

	// GetPermissionsByIDs returns permissions for the given IDs in arbitrary order.
	GetPermissionsByIDs(ctx context.Context, ids []uuid.UUID) ([]models.Permission, error)
}
