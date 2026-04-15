package params

// ── Requests ──────────────────────────────────────────────────────────────────

// CreateRoleRequest is the body for POST /roles.
// Permissions is a list of "resource:action" strings; unknown entries return 400.
type CreateRoleRequest struct {
	Slug        string   `json:"slug"                  validate:"required,min=2,max=64"`
	Name        string   `json:"name"                  validate:"required,min=1,max=100"`
	Description string   `json:"description,omitempty" validate:"max=500"`
	Permissions []string `json:"permissions,omitempty"` // ["users:list", ...]
}

// UpdateRoleRequest is the body for PUT /roles/{id}.
// Slug is immutable after creation. Permissions nil = unchanged; [] = clear all.
type UpdateRoleRequest struct {
	Name        *string   `json:"name,omitempty"         validate:"omitempty,min=1,max=100"`
	Description *string   `json:"description,omitempty"  validate:"omitempty,max=500"`
	Permissions *[]string `json:"permissions,omitempty"`
}

// ── Responses ─────────────────────────────────────────────────────────────────

// RoleResponse is a single role with its permissions materialised.
type RoleResponse struct {
	ID          string               `json:"id"`
	Slug        string               `json:"slug"`
	Name        string               `json:"name"`
	Description string               `json:"description,omitempty"`
	IsSystem    bool                 `json:"isSystem"`
	Enabled     bool                 `json:"enabled"`
	Permissions []PermissionResponse `json:"permissions"`
	CreatedAt   string               `json:"createdAt"`
	UpdatedAt   string               `json:"updatedAt"`
}

// ListRolesResponse is the paginated list payload for GET /roles.
type ListRolesResponse struct {
	Roles  []RoleResponse `json:"roles"`
	Total  int64          `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

// PermissionResponse is a single permission row.
type PermissionResponse struct {
	ID          string `json:"id"`
	Resource    string `json:"resource"`
	Action      string `json:"action"`
	Description string `json:"description,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
}

// ListPermissionsResponse is the paginated list payload for GET /permissions.
type ListPermissionsResponse struct {
	Permissions []PermissionResponse `json:"permissions"`
	Total       int64                `json:"total"`
	Limit       int                  `json:"limit"`
	Offset      int                  `json:"offset"`
}

// UserPermissionsResponse is the effective set for a specific user.
// Used by GET /me/permissions and GET /users/{id}/permissions.
type UserPermissionsResponse struct {
	UserID      string   `json:"userId"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"` // "resource:action" strings; contains "*" for SuperAdmin
}
