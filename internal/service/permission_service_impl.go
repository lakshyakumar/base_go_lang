package service

import (
	"context"
	"fmt"
	"time"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/google/uuid"
)

type permissionServiceImpl struct {
	permissionRepo     repository.PermissionRepo
	rolePermissionRepo repository.RolePermissionRepo
	userRoleRepo       repository.UserRoleRepo
	cache              PermissionCache
}

// NewPermissionService returns a PermissionService.
func NewPermissionService(
	permissionRepo repository.PermissionRepo,
	rolePermissionRepo repository.RolePermissionRepo,
	userRoleRepo repository.UserRoleRepo,
	cache PermissionCache,
) PermissionService {
	return &permissionServiceImpl{
		permissionRepo:     permissionRepo,
		rolePermissionRepo: rolePermissionRepo,
		userRoleRepo:       userRoleRepo,
		cache:              cache,
	}
}

// Name satisfies InitializableService.
func (s *permissionServiceImpl) Name() string { return PERMISSION_SERVICE }

// Init satisfies InitializableService.
func (s *permissionServiceImpl) Init(_ *ServiceRegistry) {}

func (s *permissionServiceImpl) RegisterAll(ctx context.Context, seeds []repository.PermissionSeed) error {
	if err := s.permissionRepo.UpsertMany(ctx, seeds); err != nil {
		logger.Log.Errorf("permissionServiceImpl -> RegisterAll: %v", err)
		return fmt.Errorf("permissionServiceImpl -> RegisterAll: %w", err)
	}
	logger.Log.Infof("permissionServiceImpl -> RegisterAll: %d permissions registered", len(seeds))
	return nil
}

func (s *permissionServiceImpl) GetRoleSlugsForUser(ctx context.Context, userID uuid.UUID) ([]string, error) {
	slugs, err := s.userRoleRepo.GetEnabledRoleSlugsByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("permissionServiceImpl -> GetRoleSlugsForUser: %w", err)
	}
	return slugs, nil
}

func (s *permissionServiceImpl) ResolveUserPermissions(ctx context.Context, userID uuid.UUID) (PermissionSet, error) {
	// Cache hit short-circuits everything.
	if set, ok := s.cache.Get(userID); ok {
		return set, nil
	}

	// SuperAdmin bypass — check slugs before enumerating permissions.
	slugs, err := s.userRoleRepo.GetEnabledRoleSlugsByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("permissionServiceImpl -> ResolveUserPermissions: %w", err)
	}
	for _, slug := range slugs {
		if slug == models.RoleSlugSuperAdmin {
			// Sentinel "*" marks "all permissions". Callers holding SuperAdmin
			// should skip this path entirely, but caching the sentinel avoids
			// re-querying on every request if they do reach here.
			set := PermissionSet{"*": {}}
			s.cache.Set(userID, set)
			return set, nil
		}
	}

	roleIDs, err := s.userRoleRepo.GetEnabledRoleIDsByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("permissionServiceImpl -> ResolveUserPermissions: %w", err)
	}

	perms, err := s.rolePermissionRepo.GetPermissionsByRoleIDs(ctx, roleIDs)
	if err != nil {
		return nil, fmt.Errorf("permissionServiceImpl -> ResolveUserPermissions: %w", err)
	}

	// FUTURE: project-scoped permission hook — merge in project-specific
	// permission rows here (e.g. from a projects_user_permissions table)
	// before caching, so project-scoped checks read from the same cache entry.

	set := make(PermissionSet, len(perms))
	for _, p := range perms {
		set[p.Key()] = struct{}{}
	}
	s.cache.Set(userID, set)
	return set, nil
}

func (s *permissionServiceImpl) HasPermission(ctx context.Context, userID uuid.UUID, resource, action string) (bool, error) {
	set, err := s.ResolveUserPermissions(ctx, userID)
	if err != nil {
		return false, err
	}
	// SuperAdmin sentinel: presence of "*" means all permissions granted.
	if _, all := set["*"]; all {
		return true, nil
	}
	return set.Has(resource, action), nil
}

func (s *permissionServiceImpl) ListAll(ctx context.Context, p params.PaginationConditions) (*params.ListPermissionsResponse, error) {
	perms, total, err := s.permissionRepo.GetPermissions(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("permissionServiceImpl -> ListAll: %w", err)
	}
	items := make([]params.PermissionResponse, len(perms))
	for i, perm := range perms {
		items[i] = mapPermissionToResponse(&perm)
	}
	return &params.ListPermissionsResponse{
		Permissions: items,
		Total:       total,
		Limit:       p.ResolvedLimit(),
		Offset:      p.ResolvedOffset(),
	}, nil
}

func (s *permissionServiceImpl) Cache() PermissionCache { return s.cache }

// mapPermissionToResponse converts a DB model to its API response shape.
func mapPermissionToResponse(p *models.Permission) params.PermissionResponse {
	r := params.PermissionResponse{
		ID:        p.ID.String(),
		Resource:  p.Resource,
		Action:    p.Action,
		CreatedAt: p.CreatedAt.Format(time.RFC3339),
		UpdatedAt: p.UpdatedAt.Format(time.RFC3339),
	}
	if p.Description != nil {
		r.Description = *p.Description
	}
	return r
}
