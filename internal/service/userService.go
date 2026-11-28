package service

import (
	"fmt"

	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/dto"
	apperror "github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/error"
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
	username := ctx.MustGet("username")
	if username != uname {
		strRole := fmt.Sprint(ctx.MustGet("role"))
		if strRole != "reporting_lead" {
			return nil, apperror.ErrUnauthorized
		}
	}
	var user dto.UserResponse
	err := s.UserRepo.GetUserByUsername(ctx, uname, &user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *UserService) EditUserById(ctx *gin.Context, id uuid.UUID, req dto.UserEditRequest) error {
	loginID := ctx.MustGet("userId")
	if id.String() != loginID {
		return apperror.ErrUnauthorized
	}
	// fmt.Println("reached outside verification")
	err := s.UserRepo.EditUserById(ctx, id, &req)
	if err != nil {
		return err
	}
	return nil
}

func (s *UserService) DeleteUserById(ctx *gin.Context, id string) error {
	if fmt.Sprint(ctx.MustGet("role")) != "reporting_lead" {
		return apperror.ErrUnauthorized
	}
	err := s.UserRepo.DeleteUserById(ctx, id)
	if err != nil {
		return err
	}
	return nil
}
