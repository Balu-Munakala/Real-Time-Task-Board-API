package dto

import (
	"time"

	"github.com/google/uuid"
)

type ProjectRequest struct {
	Name        *string `json:"name"`
	Key         *string `json:"key"`
	Description *string `json:"description"`
}

type ProjectResponse struct {
	Id uuid.UUID `json:"id"`
	ProjectRequest
	CreatedBy uuid.UUID `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

type UpdateProjectResponose struct {
	Id uuid.UUID `json:"id"`
	ProjectRequest
	CreatedBy uuid.UUID `json:"created_by"`
	UpdatedAt time.Time `json:"updated_at"`
}
