package routes

import (
	"demo/controller"
	"demo/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	v1 := r.Group("/v1")
	{
		// Auth endpoints
		auth := v1.Group("/auth")
		{
			auth.POST("/register", controller.CreateUser)
			auth.POST("/login", controller.Login)
		}

		// Protected user endpoints
		users := v1.Group("/user")
		users.Use(middleware.JWTAuthMiddleware())
		{
			users.GET("/list", controller.GetAllUsers)
			users.GET("/:id", controller.GetUser)
			users.PUT("/:id", controller.UpdateUser)
			users.DELETE("/:id", controller.DeleteUser)
		}
	}
}
