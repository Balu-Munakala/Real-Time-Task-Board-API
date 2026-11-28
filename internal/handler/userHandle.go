package handler

import (
	"errors"
	"fmt"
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
	id := ctx.Param("username")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "unable to get id: " + id})
		return
	}

	resp, err := h.UserService.GetUserByUsername(ctx, id)
	if err != nil {
		if errors.Is(err, apperror.ErrUnauthorized) {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "access restricted"})
			return
		}
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"response": resp})
}

func (h *UserHandler) EditUserById(ctx *gin.Context) {
	id := ctx.Param("user_id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Invalid ID :" + id})
		return
	}
	var req dto.UserEditRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	uuidstr, err := uuid.Parse(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid UUID: %s", id)})
		return
	}
	err = h.UserService.EditUserById(ctx, uuidstr, req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"status": "success"})
}

func (h *UserHandler) DeleteUserById(ctx *gin.Context) {
	id := ctx.Param("user_id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Invalid ID :" + id})
		return
	}
	err := h.UserService.DeleteUserById(ctx, id)
	if err != nil {
		if errors.Is(err, apperror.ErrUnauthorized) {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized operation"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"status": "user deleted"})
}
