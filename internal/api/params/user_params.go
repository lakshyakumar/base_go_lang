package params

// ── Requests ──────────────────────────────────────────────────────────────────

// CreateUserRequest is the body for POST /users.
type CreateUserRequest struct {
	FirstName string `json:"firstName" validate:"required,min=1,max=100"`
	LastName  string `json:"lastName"  validate:"required,min=1,max=100"`
	Email     string `json:"email"     validate:"required,email"`
	Password  string `json:"password"  validate:"required,password_complexity"`
	UserType  string `json:"userType"  validate:"required,oneof=merchant user admin"`
	Phone     string `json:"phone"     validate:"omitempty,max=20"`
	Timezone  string `json:"timezone"  validate:"omitempty,max=50"`
}

// UpdateUserRequest is the body for PUT /users/{id}.
// All fields are optional — only non-zero values are applied.
type UpdateUserRequest struct {
	FirstName string `json:"firstName" validate:"omitempty,min=1,max=100"`
	LastName  string `json:"lastName"  validate:"omitempty,min=1,max=100"`
	Phone     string `json:"phone"     validate:"omitempty,max=20"`
	Timezone  string `json:"timezone"  validate:"omitempty,max=50"`
}

// ── Responses ─────────────────────────────────────────────────────────────────

// UserResponse is the public representation of a user. PasswordHash is never included.
type UserResponse struct {
	ID                  string  `json:"id"`
	FirstName           string  `json:"firstName"`
	LastName            string  `json:"lastName"`
	Email               string  `json:"email"`
	Status              string  `json:"status"`
	Role                string  `json:"role"`
	UserType            string  `json:"userType"`
	EmailStatus         string  `json:"emailStatus"`
	Phone               *string `json:"phone,omitempty"`
	PhoneVerified       bool    `json:"phoneVerified"`
	Timezone            string  `json:"timezone"`
	LastLoginAt         *string `json:"lastLoginAt,omitempty"`
	FailedLoginAttempts int     `json:"failedLoginAttempts"`
	CreatedAt           string  `json:"createdAt"`
	UpdatedAt           string  `json:"updatedAt"`
}

// CreateUserResponse is returned by POST /users.
// VerificationToken is the raw email-verification token.
// TODO: remove this field once the mailing service is ready — deliver via email instead.
type CreateUserResponse struct {
	User              UserResponse `json:"user"`
	VerificationToken string       `json:"verificationToken"`
}

// GetUsersResponse is returned by GET /users.
type GetUsersResponse struct {
	Users  []UserResponse `json:"users"`
	Total  int64          `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}
