package models

import (
	"time"

	"github.com/google/uuid"
)

// UserToken represents a one-shot token used for email verification,
// password reset, or 2FA OTP. The raw token is never stored — only
// its SHA-256 hex digest is persisted.
type UserToken struct {
	ID        uuid.UUID  `db:"id"         json:"id"`
	UserID    uuid.UUID  `db:"user_id"    json:"userId"`
	TokenHash string     `db:"token_hash" json:"-"`
	TokenType string     `db:"token_type" json:"tokenType"`
	ExpiresAt time.Time  `db:"expires_at" json:"expiresAt"`
	UsedAt    *time.Time `db:"used_at"    json:"usedAt,omitempty"`
	CreatedAt time.Time  `db:"created_at" json:"createdAt"`
}
