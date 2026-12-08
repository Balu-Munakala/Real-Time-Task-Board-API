package service

import (
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/dto"
	apperror "github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/error"
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/model"
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ProjectMemberService struct {
	ProjectMemberRepository *repository.ProjectMemberRepository
}

func NewProjectMemberService(r *repository.ProjectMemberRepository) *ProjectMemberService {
	return &ProjectMemberService{ProjectMemberRepository: r}
}

func (s *ProjectMemberService) ListProjectMembers(ctx *gin.Context, puuid uuid.UUID) (*[]dto.ProjectMemberResponse, error) {

	// check for the authorization
	// role := ctx.MustGet("role")
	// uid := ctx.GetString("userId")
	// fmt.Printf("role: %v\nuserId: %s", role, uid)
	if err := s.authorize(ctx, puuid); err != nil {
		// fmt.Println("Inside authorize error")
		return nil, err
	}

	list, err := s.ProjectMemberRepository.ListProjectMembers(ctx, puuid)
	if err != nil {
		return nil, err
	}

	return list, nil
}

func (s *ProjectMemberService) authorize(ctx *gin.Context, puuid uuid.UUID) error {
	role := ctx.MustGet("role").(model.Role)
	// fmt.Println("role: ", role)
	if role == model.RoleRL {
		return nil
	}
	// fmt.Println("Not returning for role")
	uuuid := ctx.MustGet("userId").(uuid.UUID)
	// uuuid, err := uuid.Parse(uid)
	// if err != nil {
	// 	return apperror.ErrUnauthorized
	// }

	user, err := s.ProjectMemberRepository.GetProjectMemberById(ctx, uuuid, puuid)
	if err != nil || user == nil {
		return apperror.ErrForbidden
	}

	return nil
}

func (s *ProjectMemberService) GetMyProjectDetails(ctx *gin.Context, puuid uuid.UUID) (*dto.ProjectMemberResponse, error) {
	uuuid := ctx.MustGet("userId").(uuid.UUID)
	proj, err := s.ProjectMemberRepository.GetProjectMemberById(ctx, uuuid, puuid)
	if err != nil {
		return nil, err
	}
	return proj, nil
}

func (s *ProjectMemberService) AddProjectMembers(ctx *gin.Context, member dto.AddProjectMemberRequest, puuid uuid.UUID) (*dto.ProjectMemberResponse, error) {
	role := ctx.MustGet("role")
	if role.(model.Role) != model.RoleRL {
		// fmt.Println("inside role error")
		return nil, apperror.ErrForbidden
	}
	resp, err := s.ProjectMemberRepository.AddProjectMembers(ctx, puuid, member)
	if err != nil {
		// fmt.Println("inside repo->service error")
		return nil, err
	}

	return resp, nil
}

func (s *ProjectMemberService) GetProjectMemberById(ctx *gin.Context, puuid uuid.UUID, uuuid uuid.UUID) (*dto.ProjectMemberResponse, error) {
	if err := s.authorize(ctx, puuid); err != nil {
		// fmt.Println("authorization error")
		return nil, err
	}
	resp, err := s.ProjectMemberRepository.GetProjectMemberById(ctx, uuuid, puuid)
	if err != nil {
		// fmt.Println("repo error")
		return nil, err
	}
	return resp, nil
}

func (s *ProjectMemberService) EditProjectMemberById(ctx *gin.Context, uuuid uuid.UUID, puuid uuid.UUID, role *dto.ProjectMemberRoleRequest) (*dto.ProjectMemberResponse, error) {
	if ctx.MustGet("role").(model.Role) != model.RoleRL {
		return nil, apperror.ErrForbidden
	}
	resp, err := s.ProjectMemberRepository.EditProjectMemberById(ctx, uuuid, puuid, role)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *ProjectMemberService) RemoveProjectMemberById(ctx *gin.Context, puuid uuid.UUID) error {
	if ctx.MustGet("role").(model.Role) != model.RoleRL {
		return apperror.ErrForbidden
	}
	uuuid := ctx.MustGet("userId").(uuid.UUID)
	// uuuid, err := uuid.Parse(uid)
	// if err != nil {
	// 	return apperror.ErrUnauthorized
	// }
	if err := s.ProjectMemberRepository.RemoveProjectMemberById(ctx, uuuid, puuid); err != nil {
		return err
	}
	return nil
}
