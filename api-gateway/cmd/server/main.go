package main

import (
	"github.com/gin-gonic/gin"

	"github.com/yadukrishnan2004/api-gateway/internal/clients"
	"github.com/yadukrishnan2004/api-gateway/internal/handlers"
	"github.com/yadukrishnan2004/api-gateway/internal/routes"
)

func main() {
	router := gin.Default()

	authClient := clients.NewAuthClient()

	authHandler := handlers.NewAuthHandler(
		authClient,
	)

	routes.SetupRoutes(
		router,
		authHandler,
	)

	router.Run(":8080")
}