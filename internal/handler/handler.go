package handler

import "github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/service"

type Handler struct {
	AuthHandler *AuthHandler
	UserHandler *UserHandler
}

func NewHandler(service *service.Service) *Handler {
	return &Handler{
		AuthHandler: NewAuthHandler(service.AuthService),
		UserHandler: NewUserHandler(service.UserService),
	}
}
