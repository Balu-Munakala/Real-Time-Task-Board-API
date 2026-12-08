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

type ProjectHandler struct {
	ProjectService *service.ProjectService
}

func NewProjectHandler(serv *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{ProjectService: serv}
}

func (h *ProjectHandler) GetAllProjects(ctx *gin.Context) {
	resp, err := h.ProjectService.GetAllProjects(ctx)
	if err != nil {
		if errors.Is(err, apperror.ErrForbidden) {
			ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"projects": resp})
}

func (h *ProjectHandler) GetProjectById(ctx *gin.Context) {
	id := ctx.Param("projectId")
	puuid, err := uuid.Parse(id)
	resp, err := h.ProjectService.GetProjectById(ctx, puuid)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"response": resp})
}

func (h *ProjectHandler) CreateProject(ctx *gin.Context) {
	// Get input from user
	// Create Object Reference
	var project dto.ProjectRequest
	// Binding
	if err := ctx.ShouldBindJSON(&project); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Passon to service layer
	if err := h.ProjectService.CreateProject(ctx, project); err != nil {
		if errors.Is(err, apperror.ErrForbidden) {
			ctx.JSON(http.StatusUnauthorized, gin.H{"status": err.Error()})
			return
		} else if errors.Is(err, apperror.ErrNoRowsInserted) {
			ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	ctx.JSON(http.StatusCreated, gin.H{"status": "project created"})
}

func (h *ProjectHandler) EditProjectById(ctx *gin.Context) {
	id := ctx.Param("projectId")
	puuid, err := uuid.Parse(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var project dto.ProjectRequest
	if err = ctx.ShouldBindJSON(&project); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.ProjectService.EditProjectById(ctx, project, puuid)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"project": res})
}

func (h *ProjectHandler) DeleteProjectById(ctx *gin.Context) {
	id := ctx.Param("projectId")
	puuid, err := uuid.Parse(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.ProjectService.DeleteProjectById(ctx, puuid); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusNoContent, gin.H{"status": "deleted"})
}
