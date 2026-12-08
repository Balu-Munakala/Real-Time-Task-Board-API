package server

import (
	"net/http"

	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/handler"
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/middleware"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type RouteHandler *gin.Engine

func NewRouteHandler(logr *zap.Logger, handler *handler.Handler, jwtKey string) RouteHandler {
	var router RouteHandler

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestId())
	r.Use(middleware.ZapLogger(logr))

	r.GET("/ping", func(ctx *gin.Context) { ctx.String(http.StatusOK, "PONG") })

	r.POST("/register", handler.AuthHandler.RegisterUser)
	r.POST("/login", handler.AuthHandler.Login)

	users := r.Group("/users", middleware.AuthMiddleware([]byte(jwtKey)))
	{
		users.GET("/:username", handler.UserHandler.GetUserByUsername)
		users.PATCH("/:userId", handler.UserHandler.EditUserById)
		users.DELETE("/:userId", handler.UserHandler.DeleteUserById)
	}
	projects := r.Group("/projects", middleware.AuthMiddleware([]byte(jwtKey)))
	{
		projects.GET("/", handler.ProjectHandler.GetAllProjects)
		projects.GET("/:projectId", handler.ProjectHandler.GetProjectById)
		projects.POST("/", handler.ProjectHandler.CreateProject)
		projects.PATCH("/:projectId", handler.ProjectHandler.EditProjectById)
		projects.DELETE("/:projectId", handler.ProjectHandler.DeleteProjectById)

		projects.GET("/:projectId/members", handler.ProjectMemberHandler.ListProjectMembers)
		projects.POST("/:projectId/members", handler.ProjectMemberHandler.AddProjectMembers)
		projects.GET("/:projectId/members/me", handler.ProjectMemberHandler.GetMyProjectDetails)
		projects.GET("/:projectId/members/:userId", handler.ProjectMemberHandler.GetProjectMemberById)
		projects.PATCH("/:projectId/members/:userId", handler.ProjectMemberHandler.EditProjectMemberById)
		projects.DELETE("/:projectId/members/:userId", handler.ProjectMemberHandler.RemoveProjectMemberById)
	}
	router = r

	return router
}
