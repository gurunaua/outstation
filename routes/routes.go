package routes

import (
	"outstation/controllers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB) {
	userController := controllers.NewUserController(db)
	roleController := controllers.NewRoleController(db)

	// User routes
	r.GET("/users", userController.GetUsers)
	r.GET("/users/:id", userController.GetUser)
	r.POST("/users", userController.CreateUser)
	r.PUT("/users/:id", userController.UpdateUser)
	r.DELETE("/users/:id", userController.DeleteUser)

	// Role routes
	r.GET("/roles", roleController.GetRoles)
	r.POST("/roles", roleController.CreateRole)
	r.POST("/roles/assign", roleController.AssignRole)
	r.PUT("/roles/activate", roleController.UpdateActiveRole)
	r.GET("/users/:id/roles", roleController.GetUserRoles)
}
