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
		users.GET("/:id", handler.UserHandler.GetUserByUsername)
		users.PATCH("/:id", handler.UserHandler.EditUserById)
	}
	router = r

	return router
}
