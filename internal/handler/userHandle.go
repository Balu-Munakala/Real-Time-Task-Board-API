package handler

import (
	"net/http"

	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/service"
	"github.com/gin-gonic/gin"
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
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"response": resp})
}

func (h *UserHandler) EditUserById(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Invalid ID :" + id})
		return
	}
}
