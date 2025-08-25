package main

import (
	"log"
	"outstation/config"
	"outstation/docs"
	"outstation/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title User Management API
// @version 1.0
// @description API untuk manajemen user dengan Gin, GORM dan Swagger
// @termsOfService http://swagger.io/terms/
// @license.name Apache 2.0

// @host localhost:8080
// @BasePath /api/v1
func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize database (sudah include auto migrate)
	db := config.InitDB()

	// Initialize Gin router
	r := gin.Default()

	// Swagger documentation
	docs.SwaggerInfo.BasePath = "/api/v1"
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Setup routes
	routes.SetupRoutes(r, db)

	// Start server
	log.Println("Server starting on :8080")
	log.Fatal(r.Run(":8080"))
}
