package handler

import (
	"errors"
	"net/http"

	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/dto"
	apperror "github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/error"
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserHandler struct {
	UserService *service.UserService
}

func NewUserHandler(serv *service.UserService) *UserHandler {
	return &UserHandler{UserService: serv}
}

func (h *UserHandler) GetUserByUsername(ctx *gin.Context) {
	username := ctx.Param("username")
	if username == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid username: " + username})
		return
	}

	resp, err := h.UserService.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, apperror.ErrForbidden) {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"response": resp})
}

func (h *UserHandler) EditUserById(ctx *gin.Context) {
	id := ctx.Param("userId")
	uuuid, err := uuid.Parse(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var req dto.UserEditRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err = h.UserService.EditUserById(ctx, uuuid, req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"status": "success"})
}

func (h *UserHandler) DeleteUserById(ctx *gin.Context) {
	id := ctx.Param("userId")
	uuuid, err := uuid.Parse(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err = h.UserService.DeleteUserById(ctx, uuuid)
	if err != nil {
		if errors.Is(err, apperror.ErrForbidden) {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusNoContent, gin.H{"success": "user deleted"})
}
