package model

import (
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/base"
	"github.com/google/uuid"
)

type ActionType string

const (
	ActionTypeCreated           ActionType = "created"
	ActionTypeUpdated           ActionType = "updated"
	ActionTypeStatusChanged     ActionType = "status_changed"
	ActionTypeAssigned          ActionType = "assigned"
	ActionTypeUnassigned        ActionType = "unassigned"
	ActionTypeSprintChanged     ActionType = "sprint_changed"
	ActionTypeCommentAdded      ActionType = "comment_added"
	ActionTypeCommentUpdated    ActionType = "comment_updated"
	ActionTypeCommentDeleted    ActionType = "comment_deleted"
	ActionTypeAttachmentAdded   ActionType = "attachment_added"
	ActionTypeAttachmentDeleted ActionType = "attachment_deleted"
)

type IssueHistory struct {
	base.BaseWithID
	base.BaseWithCreatedAt
	IssueId  uuid.UUID  `json:"issue_id" db:"issue_id"`
	ActorId  uuid.UUID  `json:"actor_id" db:"actor_id"`
	Action   ActionType `json:"action" db:"action"`
	Field    *string    `json:"field" db:"field"`
	OldValue *string    `json:"old_value" db:"old_value"`
	NewValue *string    `json:"new_value" db:"new_value"`
}
