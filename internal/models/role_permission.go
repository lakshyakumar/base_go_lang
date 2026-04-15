package models

import (
	"time"

	"github.com/google/uuid"
)

// RolePermission is the join row binding a role to a permission.
// SuperAdmin never has rows here — it is matched by slug at check time.
type RolePermission struct {
	ID           uuid.UUID `db:"id"            json:"id"`
	RoleID       uuid.UUID `db:"role_id"       json:"roleId"`
	PermissionID uuid.UUID `db:"permission_id" json:"permissionId"`
	CreatedAt    time.Time `db:"created_at"    json:"createdAt"`
}
