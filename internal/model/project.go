package model

import (
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/base"
	"github.com/google/uuid"
)

type Project struct {
	base.Base
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Key         string    `json:"key" db:"key"`
	Description *string   `json:"description" db:"description"`
	CreatedBy   uuid.UUID `json:"created_by" db:"created_by"`
}
