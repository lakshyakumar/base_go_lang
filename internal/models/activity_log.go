package models

import "github.com/google/uuid"

// ActivityLog is an immutable record of a single authenticated, state-changing
// HTTP request. Rows are inserted by the ActivityLogger middleware and never
// updated or deleted — updated_at exists only to satisfy the BaseModel contract
// and always equals created_at.
type ActivityLog struct {
	BaseModel
	UserID     uuid.UUID `db:"user_id"     json:"userId"`
	RequestID  string    `db:"request_id"  json:"requestId"`
	Method     string    `db:"method"      json:"method"`
	Path       string    `db:"path"        json:"path"`
	StatusCode int       `db:"status_code" json:"statusCode"`
	IP         *string   `db:"ip"          json:"ip,omitempty"`
	UserAgent  *string   `db:"user_agent"  json:"userAgent,omitempty"`
}
