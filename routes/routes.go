package routes

import (
	"outstation/controllers"
	"outstation/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB) {
	userController := controllers.NewUserController(db)
	roleController := controllers.NewRoleController(db)

	// API v1 group dengan rate limiting
	v1 := r.Group("/api/v1")
	v1.Use(middleware.RateLimiter()) // 60 requests per minute
	{
		// User routes - read operations (standard rate limit)
		userReadRoutes := v1.Group("/users")
		{
			userReadRoutes.GET("", userController.GetUsers)
			userReadRoutes.GET("/:id", userController.GetUser)
			userReadRoutes.GET("/:id/roles", roleController.GetUserRoles)
		}

		// User routes - write operations (strict rate limit)
		userWriteRoutes := v1.Group("/users")
		// userWriteRoutes.Use(middleware.StrictRateLimiter()) // 10 requests per minute
		{
			userWriteRoutes.POST("", userController.CreateUser)
			userWriteRoutes.PUT("/:id", userController.UpdateUser)
			userWriteRoutes.DELETE("/:id", userController.DeleteUser)
		}

		// Role routes (standard rate limit)
		roleRoutes := v1.Group("/roles")
		{
			roleRoutes.GET("", roleController.GetRoles)
			roleRoutes.POST("", roleController.CreateRole)
			roleRoutes.POST("/assign", roleController.AssignRole)
			roleRoutes.PUT("/activate", roleController.UpdateActiveRole)
		}
	}
}
