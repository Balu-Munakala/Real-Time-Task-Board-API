package service

import (
	"fmt"

	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/dto"
	apperror "github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/error"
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
	role := fmt.Sprint(ctx.MustGet("role"))
	if role != "reporting_lead" {
		return nil, apperror.ErrUnauthorized
	}
	projects, err := s.ProjectRepo.GetAllProjects(ctx)
	if err != nil {
		return nil, err
	}
	return projects, nil
}

func (s *ProjectService) GetProjectById(ctx *gin.Context, id string) (*dto.ProjectResponse, error) {
	// Search project members of that project and return ok
	// If the user is in the project then allow him to see the details
	var user dto.ProjectResponse
	if err := s.ProjectRepo.GetProjectById(ctx, id, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *ProjectService) CreateProject(ctx *gin.Context, project dto.ProjectRequest) error {
	role := fmt.Sprint(ctx.MustGet("role"))

	if role != "reporting_lead" {
		return apperror.ErrUnauthorized
	}
	userid := fmt.Sprint(ctx.MustGet("userId"))
	fmt.Println(userid)

	useruuid, err := uuid.Parse(userid)
	if err != nil {
		fmt.Println("Error while parsing")
		return err
	}

	if err := s.ProjectRepo.CreateProject(ctx, project, useruuid); err != nil {
		return err
	}
	return nil
}

func (s *ProjectService) EditProjectById(ctx *gin.Context, project dto.ProjectRequest, id string) (*dto.UpdateProjectResponose, error) {
	role := fmt.Sprint(ctx.MustGet("role"))

	if role != "reporting_lead" {
		return nil, apperror.ErrUnauthorized
	}
	iduuid, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}
	res, err := s.ProjectRepo.EditProjectById(ctx, project, iduuid)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *ProjectService) DeleteProjectById(ctx *gin.Context, id string) error {
	role := fmt.Sprint(ctx.MustGet("role"))

	if role != "reporting_lead" {
		return apperror.ErrUnauthorized
	}
	iduuid, err := uuid.Parse(id)
	if err != nil {
		return err
	}
	if err = s.ProjectRepo.DeleteProjectById(ctx, iduuid); err != nil {
		return err
	}
	return nil
}
