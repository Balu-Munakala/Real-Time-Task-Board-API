package service

import "github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/repository"

type Service struct {
	AuthService    *AuthService
	UserService    *UserService
	ProjectService *ProjectService
}

func NewService(repo *repository.Repository, jwtKey string) *Service {
	return &Service{
		AuthService:    NewAuthService(repo.AuthRepo, jwtKey),
		UserService:    NewUserService(repo.UserRepo),
		ProjectService: NewProjectService(repo.ProjectRepo),
	}
}
