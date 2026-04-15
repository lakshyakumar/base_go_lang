package service

import (
	"context"
	"errors"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/google/uuid"
)

// Sentinel errors returned by RoleService.
var (
	ErrUnknownPermission        = errors.New("one or more permissions are not registered")
	ErrCannotModifySystemRole   = errors.New("system roles cannot be modified or deleted")
	ErrCannotDisableDefaultRole = errors.New("the default User role cannot be disabled")
)

// RoleService owns the role lifecycle plus role↔user and role↔permission writes.
// It is a deliberate composite: these three tables are manipulated together in
// every operation, and keeping the writes in one service avoids a transaction
// jungle across repos.
//
// It does NOT own UserRepo. UserService calls AssignDefaultRole on signup;
// AuthService calls PermissionService.GetRoleSlugsForUser when signing JWTs.
type RoleService interface {
	CreateRole(ctx context.Context, req *params.CreateRoleRequest) (*params.RoleResponse, error)
	GetRole(ctx context.Context, id string) (*params.RoleResponse, error)
	ListRoles(ctx context.Context, p params.PaginationConditions) (*params.ListRolesResponse, error)
	UpdateRole(ctx context.Context, id string, req *params.UpdateRoleRequest) (*params.RoleResponse, error)
	DeleteRole(ctx context.Context, id string) error

	EnableRole(ctx context.Context, id string) error
	DisableRole(ctx context.Context, id string) error

	AssignRoleToUser(ctx context.Context, userID, roleID uuid.UUID, assignedBy *uuid.UUID) error
	RevokeRoleFromUser(ctx context.Context, userID, roleID uuid.UUID) error

	// AssignDefaultRole assigns the "user" role to the given user. Called from
	// UserService.CreateUser on signup. assigned_by is nil (system assignment).
	AssignDefaultRole(ctx context.Context, userID uuid.UUID) error

	// GetRoleSlugsForUser returns the enabled role slugs assigned to the user.
	// Used by UserService to embed roles in user responses. Safe to call for
	// unknown users — returns an empty slice.
	GetRoleSlugsForUser(ctx context.Context, userID uuid.UUID) ([]string, error)

	// ApplyConfigToggles reads role.<slug>.enabled keys from app_configs and
	// writes the resulting enabled flag into roles. Called from registry.Startup
	// after AppConfigService.SyncFromEnv so env-var overrides propagate.
	ApplyConfigToggles(ctx context.Context) error

	// SeedSystemRoles upserts the SuperAdmin and User rows. Idempotent.
	// Called at startup after PermissionService.RegisterAll.
	SeedSystemRoles(ctx context.Context) error
}
