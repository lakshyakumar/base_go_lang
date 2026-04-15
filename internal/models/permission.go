package models

// Permission represents a single "resource:action" capability. Permissions are
// registered in code at startup (see permissions_seed.go) and never created at
// runtime.
//
// FUTURE: project-scoped permission hook — Resource is deliberately a plain
// string so values like "project:<uuid>:read" or "project:*:read" can be used
// without any schema change.
type Permission struct {
	BaseModel
	Resource    string  `db:"resource"    json:"resource"`
	Action      string  `db:"action"      json:"action"`
	Description *string `db:"description" json:"description,omitempty"`
}

// Key returns the canonical "resource:action" string used in JWT checks,
// permission cache keys, and error messages.
func (p Permission) Key() string {
	return p.Resource + ":" + p.Action
}
