package config

import (
	"fmt"
	"log"
	"os"
	"outstation/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	// Get database configuration from environment variables
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "outstation_user")
	password := getEnv("DB_PASSWORD", "password")
	dbname := getEnv("DB_NAME", "outstation")
	sslmode := getEnv("DB_SSLMODE", "disable")
	timezone := getEnv("DB_TIMEZONE", "Asia/Jakarta")

	// Build PostgreSQL DSN (Data Source Name)
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		host, user, password, dbname, port, sslmode, timezone)

	// Open database connection
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL database:", err)
	}

	log.Println("PostgreSQL database connected successfully")

	// Auto migrate tables
	err = db.AutoMigrate(&models.User{}, &models.Role{}, &models.UserRole{})
	if err != nil {
		log.Printf("Migration error: %v", err)
		log.Fatal("Failed to migrate database:", err)
	} else {
		log.Println("Database migration completed successfully")
	}

	// Add unique constraint for active role per user
	db.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_user_active_role 
		ON user_roles (user_id) 
		WHERE is_active = true
	`)

	return db
}

// Helper function to get environment variable with default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
