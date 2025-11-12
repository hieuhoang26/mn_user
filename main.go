package main

import (
	"demo/config"
	_ "demo/docs"
	"demo/routes"
	"net/http"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"log"

	"github.com/gin-gonic/gin"
)

// @title           User Service API
// @version         1.0
// @description     This is a user service with authentication and CRUD.
// @host            localhost:3000
// @BasePath        /v1
func main() {
	if err := config.ConnectDb(); err != nil {
		log.Fatal(err)
	}
	// Gin
	r := gin.Default()

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	routes.SetupRoutes(r)

	if err := r.Run(":3000"); err != nil {
		log.Fatal(err)
	}
}
