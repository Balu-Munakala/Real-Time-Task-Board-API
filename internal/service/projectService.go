package service

import (
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/dto"
	apperror "github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/error"
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/model"
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ProjectService struct {
	ProjectRepo *repository.ProjectRepository
}

func NewProjectService(ProjectRepository *repository.ProjectRepository) *ProjectService {
	return &ProjectService{
		ProjectRepo: ProjectRepository,
	}
}

func (s *ProjectService) GetAllProjects(ctx *gin.Context) ([]dto.ProjectResponse, error) {
	role := ctx.MustGet("role").(model.Role)
	if role != model.RoleRL {
		return nil, apperror.ErrForbidden
	}
	projects, err := s.ProjectRepo.GetAllProjects(ctx)
	if err != nil {
		return nil, err
	}
	return projects, nil
}

func (s *ProjectService) GetProjectById(ctx *gin.Context, puuid uuid.UUID) (*dto.ProjectResponse, error) {
	// Search project members of that project and return ok
	// If the user is in the project then allow him to see the details
	resp, err := s.ProjectRepo.GetProjectById(ctx, puuid)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *ProjectService) CreateProject(ctx *gin.Context, project dto.ProjectRequest) error {
	role := ctx.MustGet("role").(model.Role)

	if role != model.RoleRL {
		return apperror.ErrForbidden
	}
	uuuid := ctx.MustGet("userId").(uuid.UUID)

	if err := s.ProjectRepo.CreateProject(ctx, project, uuuid); err != nil {
		return err
	}
	return nil
}

func (s *ProjectService) EditProjectById(ctx *gin.Context, project dto.ProjectRequest, puuid uuid.UUID) (*dto.UpdateProjectResponose, error) {
	role := ctx.MustGet("role").(model.Role)

	if role != model.RoleRL {
		return nil, apperror.ErrForbidden
	}
	res, err := s.ProjectRepo.EditProjectById(ctx, project, puuid)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *ProjectService) DeleteProjectById(ctx *gin.Context, puuid uuid.UUID) error {
	role := ctx.MustGet("role").(model.Role)

	if role != model.RoleRL {
		return apperror.ErrForbidden
	}
	if err := s.ProjectRepo.DeleteProjectById(ctx, puuid); err != nil {
		return err
	}
	return nil
}
