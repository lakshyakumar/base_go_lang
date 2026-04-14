package models

import (
	"time"

	"github.com/google/uuid"
)

// RefreshToken represents a long-lived, revocable session token.
// The raw opaque token is never stored — only its SHA-256 hex digest is persisted.
// Rotated on every use; revoked_at is set on logout or explicit revocation.
type RefreshToken struct {
	ID        uuid.UUID  `db:"id"         json:"id"`
	UserID    uuid.UUID  `db:"user_id"    json:"userId"`
	TokenHash string     `db:"token_hash" json:"-"`
	ExpiresAt time.Time  `db:"expires_at" json:"expiresAt"`
	RevokedAt *time.Time `db:"revoked_at" json:"revokedAt,omitempty"`
	UserAgent *string    `db:"user_agent" json:"userAgent,omitempty"`
	IPAddress *string    `db:"ip_address" json:"ipAddress,omitempty"`
	CreatedAt time.Time  `db:"created_at" json:"createdAt"`
}
