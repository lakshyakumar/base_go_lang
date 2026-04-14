package models

import (
	"time"

	"github.com/google/uuid"
)

// BaseModel is embedded in every DB model.
// Do not define custom ID, CreatedAt, or UpdatedAt on any model.
type BaseModel struct {
	ID        uuid.UUID `db:"id"         json:"id"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

// NewBaseModel returns a BaseModel with a randomly generated UUID.
// Use this when constructing a new domain struct before inserting into the DB —
// the ID is available immediately in Go without waiting for a DB round-trip.
//
// DB columns must still carry DEFAULT gen_random_uuid() as a fallback, but the
// preferred pattern is to generate the ID here and pass it explicitly in INSERT.
func NewBaseModel() BaseModel {
	return BaseModel{ID: uuid.New()}
}
