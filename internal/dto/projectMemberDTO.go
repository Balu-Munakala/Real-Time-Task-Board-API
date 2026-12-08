package dto

import (
	"time"

	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/model"
	"github.com/google/uuid"
)

type ProjectMemberResponse struct {
	AddProjectMemberRequest
	Id        uuid.UUID `json:"id"`
	ProjectId uuid.UUID `json:"project_id"`
	JoinedAt  time.Time `json:"joined_at"`
}

type ProjectMemberUserIdRequest struct {
	UserId uuid.UUID `json:"user_id" binding:"required"`
}

type ProjectMemberRoleRequest struct {
	Role model.ProjectRole `json:"role" binding:"required,oneof=admin member viewer"`
}

type AddProjectMemberRequest struct {
	ProjectMemberUserIdRequest
	ProjectMemberRoleRequest
}
