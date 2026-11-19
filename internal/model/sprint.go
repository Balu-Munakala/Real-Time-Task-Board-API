package model

import (
	"time"

	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/base"
	"github.com/google/uuid"
)

type Status string

const (
	StatusPlanned   Status = "planned"
	StatusActive    Status = "active"
	StatusCompleted Status = "completed"
)

type Sprint struct {
	base.Base
	ProjectId    uuid.UUID  `json:"project_id" db:"project_id"`
	Name         string     `json:"name" db:"name"`
	Goal         *string    `json:"goal" db:"goal"`
	StartDate    *time.Time `json:"start_date" db:"start_date"`
	EndDate      *time.Time `json:"end_date" db:"end_date"`
	SprintStatus Status     `json:"status" db:"status"`
	StartedAt    *time.Time `json:"started_at" db:"started_at"`
	EndedAt      *time.Time `json:"ended_at" db:"ended_at"`
	CreatedBy    uuid.UUID  `json:"created_by" db:"created_by"`
}
