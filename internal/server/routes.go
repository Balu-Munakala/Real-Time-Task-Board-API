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
		users.PATCH("/:user_id", handler.UserHandler.EditUserById)
		users.DELETE("/:user_id", handler.UserHandler.DeleteUserById)
	}
	projects := r.Group("/projects", middleware.AuthMiddleware([]byte(jwtKey)))
	{
		projects.GET("/", handler.ProjectHandler.GetAllProjects)
		projects.GET("/:project_id", handler.ProjectHandler.GetProjectById)
		projects.POST("/", handler.ProjectHandler.CreateProject)
		projects.PATCH("/:project_id", handler.ProjectHandler.EditProjectById)
		projects.DELETE("/:project_id", handler.ProjectHandler.DeleteProjectById)
	}
	router = r

	return router
}
