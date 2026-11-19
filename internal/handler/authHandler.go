package handler

import (
	"net/http"

	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/dto"
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/service"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	AuthService *service.AuthService
}

func NewAuthHandler(serv *service.AuthService) *AuthHandler {
	return &AuthHandler{AuthService: serv}
}

func (h *AuthHandler) RegisterUser(ctx *gin.Context) {
	var req dto.CreateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "invalid request body: " + err.Error(), "request body": req})
		return
	}
	res, err := h.AuthService.RegisterUser(ctx, req)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"success": true, "user": res})
}

func (h *AuthHandler) Login(ctx *gin.Context) {
	var login dto.LoginRequest
	if err := ctx.ShouldBindJSON(&login); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	token, err := h.AuthService.Login(ctx, login)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	ctx.SetCookie(
		"session_token",
		token,
		3600,
		"/",
		"",
		true,
		true,
	)
	ctx.JSON(http.StatusAccepted, gin.H{"login": "success"})
}
