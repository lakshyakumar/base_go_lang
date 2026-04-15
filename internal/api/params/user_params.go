package params

// ── Requests ──────────────────────────────────────────────────────────────────

// CreateUserRequest is the body for POST /auth/signup.
// Role is not accepted here — RoleService.AssignDefaultRole decides (first user
// → SuperAdmin, everyone else → Merchant).
type CreateUserRequest struct {
	FirstName string `json:"firstName"       validate:"required,min=1,max=100"`
	LastName  string `json:"lastName"        validate:"required,min=1,max=100"`
	Email     string `json:"email"           validate:"required,email"`
	Password  string `json:"password"        validate:"required,password_complexity"`
	Phone     string `json:"phone,omitempty" validate:"omitempty,phone_e164"`
}

// UpdateUserRequest is the body for PUT /users/{id}.
// All fields are optional — only non-zero values are applied.
type UpdateUserRequest struct {
	FirstName string `json:"firstName,omitempty" validate:"omitempty,min=1,max=100"`
	LastName  string `json:"lastName,omitempty"  validate:"omitempty,min=1,max=100"`
	Phone     string `json:"phone,omitempty"     validate:"omitempty,phone_e164"`
}

// ── Responses ─────────────────────────────────────────────────────────────────

// UserResponse is the public representation of a user. PasswordHash is never included.
type UserResponse struct {
	ID                  string   `json:"id"`
	FirstName           string   `json:"firstName"`
	LastName            string   `json:"lastName"`
	Email               string   `json:"email"`
	Status              string   `json:"status"`
	EmailStatus         string   `json:"emailStatus"`
	Phone               *string  `json:"phone,omitempty"`
	PhoneVerified       bool     `json:"phoneVerified"`
	LastLoginAt         *string  `json:"lastLoginAt,omitempty"`
	FailedLoginAttempts int      `json:"failedLoginAttempts"`
	Roles               []string `json:"roles"` // enabled role slugs; empty slice when none
	CreatedAt           string   `json:"createdAt"`
	UpdatedAt           string   `json:"updatedAt"`
}

// CreateUserResponse is returned by POST /auth/signup.
// The verification token is delivered only via email (SendEmailVerificationEmail)
// — never returned in the HTTP response.
type CreateUserResponse struct {
	User UserResponse `json:"user"`
}

// GetUsersResponse is returned by GET /users.
type GetUsersResponse struct {
	Users  []UserResponse `json:"users"`
	Total  int64          `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}
