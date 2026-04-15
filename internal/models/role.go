package models

// System role slugs — hard-coded because they have special semantics:
//   - RoleSlugSuperAdmin: permission checks short-circuit (never hits role_permissions)
//   - RoleSlugAdmin:      read/update on every resource (no create/delete/assign)
//   - RoleSlugMerchant:   default role assigned to every signup after the first
//   - RoleSlugUser:       empty role (no permissions); kept for back-compat
//
// Default-role assignment rule (see RoleService.AssignDefaultRole):
//   - First user ever to sign up → SuperAdmin
//   - Every subsequent signup    → Merchant
const (
	RoleSlugSuperAdmin = "superadmin"
	RoleSlugAdmin      = "admin"
	RoleSlugMerchant   = "merchant"
	RoleSlugUser       = "user"
)

// Role is an assignable set of permissions. Users can hold multiple roles
// (see user_roles). Roles can be enabled/disabled at runtime without deleting
// them — disabling propagates via the permission cache invalidation path.
type Role struct {
	BaseModel
	Slug        string  `db:"slug"        json:"slug"`
	Name        string  `db:"name"        json:"name"`
	Description *string `db:"description" json:"description,omitempty"`
	IsSystem    bool    `db:"is_system"   json:"isSystem"`
	Enabled     bool    `db:"enabled"     json:"enabled"`
}
