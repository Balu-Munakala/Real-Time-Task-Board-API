package model

import (
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/base"
	"github.com/google/uuid"
)

type Comment struct {
	base.Base
	IssueId  uuid.UUID `json:"issue_id" db:"issue_id"`
	AuthorId uuid.UUID `json:"author_id" db:"author_id"`
	Content  string    `json:"content" db:"content"`
}
