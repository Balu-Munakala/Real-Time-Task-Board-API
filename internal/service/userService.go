package service

import (
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/dto"
	apperror "github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/error"
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/model"
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserService struct {
	UserRepo *repository.UserRepository
}

func NewUserService(userRepository *repository.UserRepository) *UserService {
	return &UserService{
		UserRepo: userRepository,
	}
}

func (s *UserService) GetUserByUsername(ctx *gin.Context, uname string) (*dto.UserResponse, error) {
	username := ctx.MustGet("username").(string)
	if username != uname {
		role := ctx.MustGet("role").(model.Role)
		if role != model.RoleRL {
			return nil, apperror.ErrForbidden
		}
	}
	user, err := s.UserRepo.GetUserByUsername(ctx, uname)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) EditUserById(ctx *gin.Context, id uuid.UUID, req dto.UserEditRequest) error {
	loginID := ctx.MustGet("userId").(uuid.UUID)
	if id != loginID {
		return apperror.ErrUnauthorized
	}
	err := s.UserRepo.EditUserById(ctx, id, &req)
	if err != nil {
		return err
	}
	return nil
}

func (s *UserService) DeleteUserById(ctx *gin.Context, id uuid.UUID) error {
	if ctx.MustGet("role").(model.Role) != model.RoleRL {
		return apperror.ErrForbidden
	}
	err := s.UserRepo.DeleteUserById(ctx, id)
	if err != nil {
		return err
	}
	return nil
}
