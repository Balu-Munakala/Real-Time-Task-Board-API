package model

import (
	"time"

	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/base"
	"github.com/google/uuid"
)

type Type string
type IssueStatus string
type IssuePriority string

const (
	TypeStory   Type = "story"
	TypeBug     Type = "bug"
	TypeFeature Type = "feature"
	TypeSubtask Type = "subtask"

	IssueStatusTodo       IssueStatus = "todo"
	IssueStatusInprogress IssueStatus = "in_progress"
	IssueStatusQa         IssueStatus = "qa"
	IssueStatusDone       IssueStatus = "done"

	IssuePriorityLow    IssuePriority = "low"
	IssuePriorityMedium IssuePriority = "medium"
	IssuePriorityHigh   IssuePriority = "high"
	IssuePriorityUrgent IssuePriority = "urgent"
)

type Issue struct {
	base.Base
	ProjectId   uuid.UUID      `json:"project_id" db:"project_id"`
	SprintId    *uuid.UUID     `json:"sprint_id" db:"sprint_id"`
	ParentId    *uuid.UUID     `json:"parent_id" db:"parent_id"`
	IssueType   Type           `json:"issue_type" db:"issue_type"`
	Title       string         `json:"title" db:"title"`
	Description *string        `json:"description" db:"description"`
	Status      IssueStatus    `json:"status" db:"status"`
	Priority    *IssuePriority `json:"priority" db:"priority"`
	CreatorId   uuid.UUID      `json:"creator_id" db:"creator_id"`
	ReporterId  uuid.UUID      `json:"reporter_id" db:"reporter_id"`
	AssigneeId  *uuid.UUID     `json:"assignee_id" db:"assignee_id"`
	DueDate     *time.Time     `json:"due_date" db:"due_date"`
}
