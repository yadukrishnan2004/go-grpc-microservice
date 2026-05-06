package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/yadukrishnan2004/api-gateway/internal/handlers"
	"github.com/yadukrishnan2004/api-gateway/internal/middleware"
)

func SetupRoutes(
	router *gin.Engine,
	authHandler *handlers.AuthHandler,
) {
	router.POST("/register", authHandler.Register)
	router.POST("/login", authHandler.Login)

	protected := router.Group("/api")

	protected.Use(middleware.AuthMiddleware())
	protected.GET("/profile", )
}
