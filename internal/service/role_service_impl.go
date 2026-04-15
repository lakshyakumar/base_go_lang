package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/google/uuid"
)

type roleServiceImpl struct {
	roleRepo           repository.RoleRepo
	rolePermissionRepo repository.RolePermissionRepo
	userRoleRepo       repository.UserRoleRepo
	permissionRepo     repository.PermissionRepo
	userRepo           repository.UserRepo
	appConfigService   AppConfigService
	permissionCache    PermissionCache
}

// NewRoleService returns a RoleService.
// userRepo is used by AssignDefaultRole to detect whether the new user is the
// first signup (gets SuperAdmin) vs. a subsequent one (gets Merchant).
func NewRoleService(
	roleRepo repository.RoleRepo,
	rolePermissionRepo repository.RolePermissionRepo,
	userRoleRepo repository.UserRoleRepo,
	permissionRepo repository.PermissionRepo,
	userRepo repository.UserRepo,
	appConfigService AppConfigService,
	permissionCache PermissionCache,
) RoleService {
	return &roleServiceImpl{
		roleRepo:           roleRepo,
		rolePermissionRepo: rolePermissionRepo,
		userRoleRepo:       userRoleRepo,
		permissionRepo:     permissionRepo,
		userRepo:           userRepo,
		appConfigService:   appConfigService,
		permissionCache:    permissionCache,
	}
}

// Name satisfies InitializableService.
func (s *roleServiceImpl) Name() string { return ROLE_SERVICE }

// Init satisfies InitializableService.
func (s *roleServiceImpl) Init(_ *ServiceRegistry) {}

// ── Role CRUD ────────────────────────────────────────────────────────────────

func (s *roleServiceImpl) CreateRole(ctx context.Context, req *params.CreateRoleRequest) (*params.RoleResponse, error) {
	permIDs, err := s.resolvePermissionIDs(ctx, req.Permissions)
	if err != nil {
		return nil, err
	}

	role := &models.Role{
		BaseModel: models.NewBaseModel(),
		Slug:      strings.ToLower(strings.TrimSpace(req.Slug)),
		Name:      req.Name,
		IsSystem:  false,
		Enabled:   true,
	}
	if req.Description != "" {
		d := req.Description
		role.Description = &d
	}

	if err := s.roleRepo.CreateRole(ctx, role); err != nil {
		return nil, err // includes ErrRoleSlugExists
	}
	if len(permIDs) > 0 {
		if err := s.rolePermissionRepo.ReplaceRolePermissions(ctx, role.ID, permIDs); err != nil {
			return nil, fmt.Errorf("roleServiceImpl -> CreateRole: %w", err)
		}
	}

	logger.Log.Infof("roleServiceImpl -> CreateRole: role %s (%s) created", role.ID, role.Slug)
	return s.buildRoleResponse(ctx, role)
}

func (s *roleServiceImpl) GetRole(ctx context.Context, id string) (*params.RoleResponse, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, repository.ErrRoleNotFound
	}
	role, err := s.roleRepo.GetRoleByID(ctx, uid)
	if err != nil {
		return nil, err
	}
	return s.buildRoleResponse(ctx, role)
}

func (s *roleServiceImpl) ListRoles(ctx context.Context, p params.PaginationConditions) (*params.ListRolesResponse, error) {
	roles, total, err := s.roleRepo.GetRoles(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("roleServiceImpl -> ListRoles: %w", err)
	}
	items := make([]params.RoleResponse, 0, len(roles))
	for i := range roles {
		resp, err := s.buildRoleResponse(ctx, &roles[i])
		if err != nil {
			return nil, err
		}
		items = append(items, *resp)
	}
	return &params.ListRolesResponse{
		Roles:  items,
		Total:  total,
		Limit:  p.ResolvedLimit(),
		Offset: p.ResolvedOffset(),
	}, nil
}

func (s *roleServiceImpl) UpdateRole(ctx context.Context, id string, req *params.UpdateRoleRequest) (*params.RoleResponse, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, repository.ErrRoleNotFound
	}

	role, err := s.roleRepo.GetRoleByID(ctx, uid)
	if err != nil {
		return nil, err
	}
	if role.IsSystem {
		return nil, ErrCannotModifySystemRole
	}

	// Apply diff.
	if req.Name != nil {
		role.Name = *req.Name
	}
	if req.Description != nil {
		d := *req.Description
		if d == "" {
			role.Description = nil
		} else {
			role.Description = &d
		}
	}

	if err := s.roleRepo.UpdateRole(ctx, role); err != nil {
		return nil, err
	}

	if req.Permissions != nil {
		permIDs, err := s.resolvePermissionIDs(ctx, *req.Permissions)
		if err != nil {
			return nil, err
		}
		if err := s.rolePermissionRepo.ReplaceRolePermissions(ctx, role.ID, permIDs); err != nil {
			return nil, fmt.Errorf("roleServiceImpl -> UpdateRole: %w", err)
		}
		s.invalidateCacheForRole(ctx, role.ID)
	}

	logger.Log.Infof("roleServiceImpl -> UpdateRole: role %s updated", role.ID)
	return s.buildRoleResponse(ctx, role)
}

func (s *roleServiceImpl) DeleteRole(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return repository.ErrRoleNotFound
	}
	role, err := s.roleRepo.GetRoleByID(ctx, uid)
	if err != nil {
		return err
	}
	if role.IsSystem {
		return ErrCannotModifySystemRole
	}

	// Snapshot affected users before the DELETE cascades user_roles.
	affected, err := s.userRoleRepo.GetUserIDsByRoleID(ctx, role.ID)
	if err != nil {
		logger.Log.Warnf("roleServiceImpl -> DeleteRole: fetching affected users failed: %v", err)
	}

	if err := s.roleRepo.DeleteRole(ctx, role.ID); err != nil {
		return err
	}

	s.permissionCache.InvalidateMany(affected)
	logger.Log.Infof("roleServiceImpl -> DeleteRole: role %s deleted (%d users affected)", role.ID, len(affected))
	return nil
}

// ── Enable / Disable ────────────────────────────────────────────────────────

func (s *roleServiceImpl) EnableRole(ctx context.Context, id string) error {
	return s.setEnabled(ctx, id, true)
}

func (s *roleServiceImpl) DisableRole(ctx context.Context, id string) error {
	return s.setEnabled(ctx, id, false)
}

func (s *roleServiceImpl) setEnabled(ctx context.Context, id string, enabled bool) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return repository.ErrRoleNotFound
	}
	role, err := s.roleRepo.GetRoleByID(ctx, uid)
	if err != nil {
		return err
	}
	// The default "user" role is not disable-able: every user would lose baseline access.
	if !enabled && role.Slug == models.RoleSlugUser {
		return ErrCannotDisableDefaultRole
	}
	if role.Enabled == enabled {
		return nil // no-op
	}
	if err := s.roleRepo.SetRoleEnabled(ctx, role.ID, enabled); err != nil {
		return err
	}
	s.invalidateCacheForRole(ctx, role.ID)
	logger.Log.Infof("roleServiceImpl -> setEnabled: role %s (%s) enabled=%v", role.ID, role.Slug, enabled)
	return nil
}

// ── User ↔ role assignment ───────────────────────────────────────────────────

func (s *roleServiceImpl) AssignRoleToUser(ctx context.Context, userID, roleID uuid.UUID, assignedBy *uuid.UUID) error {
	// Ensure the role actually exists so we don't create an orphan row via FK cascade later.
	if _, err := s.roleRepo.GetRoleByID(ctx, roleID); err != nil {
		return err
	}

	ur := &models.UserRole{
		BaseModel:  models.NewBaseModel(),
		UserID:     userID,
		RoleID:     roleID,
		AssignedBy: assignedBy,
	}
	if err := s.userRoleRepo.AssignRole(ctx, ur); err != nil {
		return err
	}
	s.permissionCache.Invalidate(userID)
	logger.Log.Infof("roleServiceImpl -> AssignRoleToUser: user %s ← role %s", userID, roleID)
	return nil
}

// GetRoleSlugsForUser delegates to the user_role repo. Mirrors
// PermissionService.GetRoleSlugsForUser (both resolve through enabled roles);
// kept on both services so callers can depend on whichever fits their domain.
func (s *roleServiceImpl) GetRoleSlugsForUser(ctx context.Context, userID uuid.UUID) ([]string, error) {
	slugs, err := s.userRoleRepo.GetEnabledRoleSlugsByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("roleServiceImpl -> GetRoleSlugsForUser: %w", err)
	}
	return slugs, nil
}

func (s *roleServiceImpl) RevokeRoleFromUser(ctx context.Context, userID, roleID uuid.UUID) error {
	if err := s.userRoleRepo.RevokeRole(ctx, userID, roleID); err != nil {
		return err
	}
	s.permissionCache.Invalidate(userID)
	logger.Log.Infof("roleServiceImpl -> RevokeRoleFromUser: user %s ← role %s", userID, roleID)
	return nil
}

// AssignDefaultRole picks the right system role for a freshly-created user and
// assigns it. The caller (UserService.CreateUser) has already inserted the user
// row, so userRepo.CountUsers includes them — the "first user" case is when
// the count is exactly 1.
//
//	count == 1  → SuperAdmin (this is the very first signup)
//	count >  1  → Merchant   (everyone else)
//
// There is a small race: two simultaneous first-ever signups could both see
// count==1 and both become SuperAdmin. That's acceptable for a bootstrap
// concern — at worst the operator demotes one manually. Locking the users
// table for this would be overkill.
func (s *roleServiceImpl) AssignDefaultRole(ctx context.Context, userID uuid.UUID) error {
	count, err := s.userRepo.CountUsers(ctx)
	if err != nil {
		return fmt.Errorf("roleServiceImpl -> AssignDefaultRole: count users: %w", err)
	}

	slug := models.RoleSlugMerchant
	if count <= 1 {
		slug = models.RoleSlugSuperAdmin
	}

	role, err := s.roleRepo.GetRoleBySlug(ctx, slug)
	if err != nil {
		return fmt.Errorf("roleServiceImpl -> AssignDefaultRole: lookup %s: %w", slug, err)
	}
	logger.Log.Infof("roleServiceImpl -> AssignDefaultRole: user %s → %s (user count = %d)", userID, slug, count)
	return s.AssignRoleToUser(ctx, userID, role.ID, nil)
}

// ── Seed + config toggles ────────────────────────────────────────────────────

// SeedSystemRoles upserts the SuperAdmin and User rows. Idempotent — re-runs on
// every boot. SuperAdmin gets no role_permissions; User gets "users:read".
func (s *roleServiceImpl) SeedSystemRoles(ctx context.Context) error {
	type systemRoleSeed struct {
		slug, name, description string
		// permissions list of "resource:action" strings.
		// nil = dynamic (SuperAdmin); empty slice = role exists with no permissions.
		permissions []string
	}
	seeds := []systemRoleSeed{
		{
			slug:        models.RoleSlugSuperAdmin,
			name:        "Super Admin",
			description: "Full access — every permission, including ones added in the future. Permissions resolved dynamically; never stored in role_permissions.",
			permissions: nil,
		},
		{
			slug:        models.RoleSlugAdmin,
			name:        "Admin",
			description: "Read and update access on every resource. Cannot create, delete, or assign roles.",
			permissions: []string{
				"users:list", "users:read", "users:update",
				"roles:list", "roles:edit",
				"permissions:list",
				"reports:view",
				"activities:list",
			},
		},
		{
			slug:        models.RoleSlugMerchant,
			name:        "Merchant",
			description: "Default role for non-first signups. Access scoped to the merchant's own data.",
			permissions: []string{"users:read"},
		},
		{
			slug:        models.RoleSlugUser,
			name:        "User",
			description: "Empty role with no permissions. Kept for back-compat; not auto-assigned.",
			permissions: []string{},
		},
	}

	for _, seed := range seeds {
		existing, err := s.roleRepo.GetRoleBySlug(ctx, seed.slug)
		if err != nil && !errors.Is(err, repository.ErrRoleNotFound) {
			return fmt.Errorf("roleServiceImpl -> SeedSystemRoles: %w", err)
		}
		var roleID uuid.UUID
		if err != nil {
			role := &models.Role{
				BaseModel:   models.NewBaseModel(),
				Slug:        seed.slug,
				Name:        seed.name,
				Description: &seed.description,
				IsSystem:    true,
				Enabled:     true,
			}
			if cerr := s.roleRepo.CreateRole(ctx, role); cerr != nil {
				return fmt.Errorf("roleServiceImpl -> SeedSystemRoles: create %s: %w", seed.slug, cerr)
			}
			roleID = role.ID
			logger.Log.Infof("roleServiceImpl -> SeedSystemRoles: created %s", seed.slug)
		} else {
			roleID = existing.ID
		}

		// Reconcile permissions for non-dynamic roles.
		if seed.permissions != nil {
			permIDs, err := s.resolvePermissionIDs(ctx, seed.permissions)
			if err != nil {
				return fmt.Errorf("roleServiceImpl -> SeedSystemRoles: resolve %s permissions: %w", seed.slug, err)
			}
			if err := s.rolePermissionRepo.ReplaceRolePermissions(ctx, roleID, permIDs); err != nil {
				return fmt.Errorf("roleServiceImpl -> SeedSystemRoles: bind %s permissions: %w", seed.slug, err)
			}
		}
	}
	return nil
}

// ApplyConfigToggles reads role.<slug>.enabled keys from app_configs and
// reconciles the roles.enabled column. Env-var overrides land in app_configs
// via the existing AppConfigService.SyncFromEnv path, so this is the final
// step in the chain: env → app_configs → roles.enabled.
func (s *roleServiceImpl) ApplyConfigToggles(ctx context.Context) error {
	// Iterate all roles (usually a small set). For each, check if a config row exists.
	roles, _, err := s.roleRepo.GetRoles(ctx, params.PaginationConditions{})
	if err != nil {
		return fmt.Errorf("roleServiceImpl -> ApplyConfigToggles: list roles: %w", err)
	}

	for _, role := range roles {
		key := fmt.Sprintf("role.%s.enabled", role.Slug)
		value, err := s.appConfigService.GetAppConfigByKey(ctx, key)
		if err != nil {
			// No config row = accept whatever is on the role row.
			continue
		}
		parsed, perr := strconv.ParseBool(strings.TrimSpace(value))
		if perr != nil {
			logger.Log.Warnf("roleServiceImpl -> ApplyConfigToggles: %s = %q is not a bool; skipping", key, value)
			continue
		}
		if parsed == role.Enabled {
			continue
		}
		// User role is always enabled — config cannot disable it.
		if !parsed && role.Slug == models.RoleSlugUser {
			logger.Log.Warnf("roleServiceImpl -> ApplyConfigToggles: refusing to disable default User role via config")
			continue
		}
		if err := s.roleRepo.SetRoleEnabled(ctx, role.ID, parsed); err != nil {
			logger.Log.Errorf("roleServiceImpl -> ApplyConfigToggles: set %s enabled=%v: %v", role.Slug, parsed, err)
			continue
		}
		logger.Log.Infof("roleServiceImpl -> ApplyConfigToggles: role %s enabled=%v (from %s)", role.Slug, parsed, key)
		s.invalidateCacheForRole(ctx, role.ID)
	}
	return nil
}

// ── helpers ──────────────────────────────────────────────────────────────────

// resolvePermissionIDs translates "resource:action" strings into permission UUIDs.
// Returns ErrUnknownPermission if any string does not map to a registered row.
func (s *roleServiceImpl) resolvePermissionIDs(ctx context.Context, keys []string) ([]uuid.UUID, error) {
	if len(keys) == 0 {
		return nil, nil
	}
	ids := make([]uuid.UUID, 0, len(keys))
	for _, key := range keys {
		resource, action, ok := strings.Cut(key, ":")
		if !ok || resource == "" || action == "" {
			return nil, fmt.Errorf("%w: %q", ErrUnknownPermission, key)
		}
		perm, err := s.permissionRepo.GetPermissionByResourceAction(ctx, resource, action)
		if err != nil {
			if errors.Is(err, repository.ErrPermissionNotFound) {
				return nil, fmt.Errorf("%w: %q", ErrUnknownPermission, key)
			}
			return nil, fmt.Errorf("roleServiceImpl -> resolvePermissionIDs: %w", err)
		}
		ids = append(ids, perm.ID)
	}
	return ids, nil
}

// buildRoleResponse materialises a Role + its permissions into the API shape.
func (s *roleServiceImpl) buildRoleResponse(ctx context.Context, role *models.Role) (*params.RoleResponse, error) {
	resp := &params.RoleResponse{
		ID:        role.ID.String(),
		Slug:      role.Slug,
		Name:      role.Name,
		IsSystem:  role.IsSystem,
		Enabled:   role.Enabled,
		CreatedAt: role.CreatedAt.Format(time.RFC3339),
		UpdatedAt: role.UpdatedAt.Format(time.RFC3339),
	}
	if role.Description != nil {
		resp.Description = *role.Description
	}

	// SuperAdmin has no rows in role_permissions — return an empty list with a
	// description note via the frontend, not here.
	if role.Slug == models.RoleSlugSuperAdmin {
		resp.Permissions = []params.PermissionResponse{}
		return resp, nil
	}

	permIDs, err := s.rolePermissionRepo.GetPermissionIDsByRoleID(ctx, role.ID)
	if err != nil {
		return nil, fmt.Errorf("roleServiceImpl -> buildRoleResponse: %w", err)
	}
	perms, err := s.permissionRepo.GetPermissionsByIDs(ctx, permIDs)
	if err != nil {
		return nil, fmt.Errorf("roleServiceImpl -> buildRoleResponse: %w", err)
	}
	resp.Permissions = make([]params.PermissionResponse, len(perms))
	for i, p := range perms {
		resp.Permissions[i] = mapPermissionToResponse(&p)
	}
	return resp, nil
}

// invalidateCacheForRole drops cached permission sets for every user holding
// the role. Best-effort — failure to list users only means stale entries age
// out via TTL instead of being evicted now.
func (s *roleServiceImpl) invalidateCacheForRole(ctx context.Context, roleID uuid.UUID) {
	users, err := s.userRoleRepo.GetUserIDsByRoleID(ctx, roleID)
	if err != nil {
		logger.Log.Warnf("roleServiceImpl -> invalidateCacheForRole: %v", err)
		return
	}
	s.permissionCache.InvalidateMany(users)
}
