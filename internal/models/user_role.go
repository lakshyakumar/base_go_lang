package models

import "github.com/google/uuid"

// UserRole is the join row binding a user to a role. A user can hold any
// number of roles. AssignedBy is nullable to allow system-initiated
// assignments (e.g. the default "user" role added on signup).
type UserRole struct {
	BaseModel
	UserID     uuid.UUID  `db:"user_id"     json:"userId"`
	RoleID     uuid.UUID  `db:"role_id"     json:"roleId"`
	AssignedBy *uuid.UUID `db:"assigned_by" json:"assignedBy,omitempty"`
}
