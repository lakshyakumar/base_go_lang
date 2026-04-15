package service

import (
	"context"
	"errors"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/google/uuid"
)

// Sentinel errors returned by PermissionService.
var (
	ErrPermissionDenied = errors.New("permission denied")
)

// PermissionService resolves a user's effective permission set and caches
// the result. It does not own role CRUD (that's RoleService).
//
// FUTURE: project-scoped permission hook — add HasProjectPermission(ctx,
// userID, projectID, action) that composes global permissions with
// project-scoped permission rows once the projects domain exists.
type PermissionService interface {
	// RegisterAll upserts the given permission seeds into the permissions table.
	// Called once at startup from registry.Startup.
	RegisterAll(ctx context.Context, seeds []repository.PermissionSeed) error

	// GetRoleSlugsForUser returns the slugs of currently-enabled roles assigned
	// to the user. Used by AuthService when signing a new access token.
	GetRoleSlugsForUser(ctx context.Context, userID uuid.UUID) ([]string, error)

	// ResolveUserPermissions computes the union of permissions across the user's
	// enabled roles. Reads from the cache first; on miss, queries the DB and
	// populates the cache with the configured TTL.
	//
	// Returns a set with sentinel key "*" for SuperAdmin — callers should check
	// the slug slice and short-circuit rather than enumerating wildcards.
	ResolveUserPermissions(ctx context.Context, userID uuid.UUID) (PermissionSet, error)

	// HasPermission reports whether the user holds the given permission.
	// Short-circuits true when the user holds the SuperAdmin role.
	HasPermission(ctx context.Context, userID uuid.UUID, resource, action string) (bool, error)

	// ListAll returns every registered permission, paginated.
	ListAll(ctx context.Context, p params.PaginationConditions) (*params.ListPermissionsResponse, error)

	// Cache exposes the underlying cache so RoleService can invalidate entries
	// on role/permission changes. Deliberately narrow — only invalidation is
	// exposed, not Get/Set.
	Cache() PermissionCache
}
