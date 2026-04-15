package models

import "time"

// User represents a registered account in the system.
// Embeds BaseModel for ID, CreatedAt, UpdatedAt.
// DeletedAt implements soft delete — nil means the record is live.
//
// Schema notes:
//   - No Role / UserType fields. Roles (incl. admin/merchant distinction) live
//     in user_roles — see models.Role and RoleService.
//   - No Country field. Product is India-only for now; phone E.164 encodes
//     the country code implicitly. Add this when expanding regions.
//   - Phone is stored in E.164 ("+14155551234"). Validate via the
//     `phone_e164` custom validator (see validators.SetupValidators).
type User struct {
	BaseModel

	FirstName           string     `db:"first_name"            json:"firstName"`
	LastName            string     `db:"last_name"             json:"lastName"`
	Email               string     `db:"email"                 json:"email"`
	PasswordHash        string     `db:"password_hash"         json:"-"`
	Status              string     `db:"status"                json:"status"`
	EmailStatus         string     `db:"email_status"          json:"emailStatus"`
	Phone               *string    `db:"phone"                 json:"phone,omitempty"`
	PhoneVerified       bool       `db:"phone_verified"        json:"phoneVerified"`
	LastLoginAt         *time.Time `db:"last_login_at"         json:"lastLoginAt,omitempty"`
	FailedLoginAttempts int        `db:"failed_login_attempts" json:"failedLoginAttempts"`
	LockedUntil         *time.Time `db:"locked_until"          json:"lockedUntil,omitempty"`
	Metadata            []byte     `db:"metadata"              json:"metadata,omitempty"`
	DeletedAt           *time.Time `db:"deleted_at"            json:"deletedAt,omitempty"`
}
