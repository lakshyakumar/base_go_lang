package params

// ── Requests ──────────────────────────────────────────────────────────────────

// LoginRequest is the body for POST /auth/login.
type LoginRequest struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// VerifyLoginOTPRequest is the body for POST /auth/verify-login-otp.
type VerifyLoginOTPRequest struct {
	Email string `json:"email" validate:"required,email"`
	OTP   string `json:"otp"   validate:"required,len=6"`
}

// ForgotPasswordRequest is the body for POST /auth/forgot-password.
type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

// ResetPasswordRequest is the body for POST /auth/reset-password.
type ResetPasswordRequest struct {
	Token       string `json:"token"       validate:"required"`
	NewPassword string `json:"newPassword" validate:"required,password_complexity"`
}

// ChangePasswordRequest is the body for POST /auth/change-password.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword" validate:"required"`
	NewPassword     string `json:"newPassword"     validate:"required,password_complexity"`
}

// ── Responses ─────────────────────────────────────────────────────────────────

// LoginOTPResponse is returned by POST /auth/login after credentials are validated.
type LoginOTPResponse struct {
	Message string `json:"message"`
}

// LoginResponse is returned by POST /auth/verify-login-otp and POST /auth/refresh.
// The refresh token is NOT included here — it is set as an HttpOnly cookie.
type LoginResponse struct {
	AccessToken string `json:"accessToken"`
	ExpiresIn   int    `json:"expiresIn"` // seconds until access token expiry
}

// ForgotPasswordResponse is returned by POST /auth/forgot-password.
type ForgotPasswordResponse struct {
	Message string `json:"message"`
}
