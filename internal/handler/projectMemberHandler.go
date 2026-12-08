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

type ProjectMemberHandler struct {
	ProjectMemberService *service.ProjectMemberService
}

func NewProjectMembersHandler(s *service.ProjectMemberService) *ProjectMemberHandler {
	return &ProjectMemberHandler{ProjectMemberService: s}
}

func (h *ProjectMemberHandler) ListProjectMembers(ctx *gin.Context) {
	pid := ctx.Param("projectId")
	puuid, err := uuid.Parse(pid)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	pmembers, err := h.ProjectMemberService.ListProjectMembers(ctx, puuid)
	if err != nil {
		if errors.Is(err, apperror.ErrForbidden) {
			ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"project members": pmembers})
}

func (h *ProjectMemberHandler) GetMyProjectDetails(ctx *gin.Context) {
	pid := ctx.Param("projectId")
	puuid, err := uuid.Parse(pid)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	projectDetails, err := h.ProjectMemberService.GetMyProjectDetails(ctx, puuid)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"details": projectDetails})
}

func (h *ProjectMemberHandler) AddProjectMembers(ctx *gin.Context) {
	var member dto.AddProjectMemberRequest
	if err := ctx.ShouldBindJSON(&member); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// fmt.Println(member)
	pid := ctx.Param("projectId")
	puuid, err := uuid.Parse(pid)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// fmt.Println(puuid)
	resp, err := h.ProjectMemberService.AddProjectMembers(ctx, member, puuid)
	if err != nil {
		if errors.Is(err, apperror.ErrForbidden) {
			ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"response": resp})
}

func (h *ProjectMemberHandler) GetProjectMemberById(ctx *gin.Context) {
	pid := ctx.Param("projectId")
	uid := ctx.Param("userId")

	puuid, err := uuid.Parse(pid)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	uuuid, err := uuid.Parse(uid)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.ProjectMemberService.GetProjectMemberById(ctx, puuid, uuuid)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"response": resp})
}

func (h *ProjectMemberHandler) EditProjectMemberById(ctx *gin.Context) {
	pid := ctx.Param("projectId")
	uid := ctx.Param("userId")

	puuid, err := uuid.Parse(pid)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	uuuid, err := uuid.Parse(uid)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var role dto.ProjectMemberRoleRequest
	if err := ctx.ShouldBindJSON(&role); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.ProjectMemberService.EditProjectMemberById(ctx, uuuid, puuid, &role)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"response": resp})
}

func (h *ProjectMemberHandler) RemoveProjectMemberById(ctx *gin.Context) {
	pid := ctx.Param("projectId")
	puuid, err := uuid.Parse(pid)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := h.ProjectMemberService.RemoveProjectMemberById(ctx, puuid); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusNoContent, gin.H{"status": "project member removed"})
}
