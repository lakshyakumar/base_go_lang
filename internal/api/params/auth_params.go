package params

// ── Requests ──────────────────────────────────────────────────────────────────

// LoginRequest is the body for POST /auth/login.
type LoginRequest struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// ── Responses ─────────────────────────────────────────────────────────────────

// LoginResponse is returned by POST /auth/login and POST /auth/refresh.
// The refresh token is NOT included here — it is set as an HttpOnly cookie.
type LoginResponse struct {
	AccessToken string `json:"accessToken"`
	ExpiresIn   int    `json:"expiresIn"` // seconds until access token expiry
}
