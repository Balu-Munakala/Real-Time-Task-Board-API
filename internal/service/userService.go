package service

import (
	"errors"

	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/dto"
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/repository"
	"github.com/gin-gonic/gin"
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
		userRole := ctx.MustGet("role")
		if userRole != "reporting_lead" {
			return nil, errors.New("Unauthorized request")
		}
	}
	var user dto.UserResponse
	err := s.UserRepo.GetUserByUsername(uname, &user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
