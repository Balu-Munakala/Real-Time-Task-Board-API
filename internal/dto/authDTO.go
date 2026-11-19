package dto

import (
	"time"

	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/model"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type CreateUserRequest struct {
	Username string     `json:"username" binding:"required"`
	Name     string     `json:"name" binding:"required"`
	Email    string     `json:"email" binding:"required"`
	Role     model.Role `json:"role" binding:"required"`
	Password string     `json:"password" binding:"required"`
}

type CreateUserResponse struct {
	Id        uuid.UUID  `json:"id"`
	Username  string     `json:"username"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	Role      model.Role `json:"role"`
	CreatedAt time.Time  `json:"created_at"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Username string
	Email    string
	Role     model.Role
	Password string
}

type MyClaims struct {
	Username string     `json:"username"`
	Email    string     `json:"email"`
	Role     model.Role `json:"role"`
	jwt.RegisteredClaims
}
