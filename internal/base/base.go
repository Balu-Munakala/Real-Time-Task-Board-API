package base

import (
	"time"

	"github.com/google/uuid"
)

type BaseWithID struct {
	ID uuid.UUID `json:"id" db:"id"`
}

type BaseWithCreatedAt struct {
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type BaseWithUpdatedAt struct {
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type Base struct {
	BaseWithID
	BaseWithCreatedAt
	BaseWithUpdatedAt
}
