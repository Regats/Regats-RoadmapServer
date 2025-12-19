package main

import (
	"fmt"
	"log"
	"os"

	"auth-service/database"
	"auth-service/models"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load("../.env"); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	// Get database configuration
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "auth_db")

	// Connect to database
	if err := database.Connect(dbHost, dbPort, dbUser, dbPassword, dbName); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migration first
	if err := database.Migrate(); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	fmt.Println("🌱 Seeding Auth Service database...")

	// Clear existing data (optional - remove if you want to keep existing data)
	clearData()

	// Seed users
	seedUsers()

	fmt.Println("✅ Auth Service seeding completed successfully!")
}

func clearData() {
	fmt.Println("🗑️  Clearing existing data...")
	database.DB.Exec("DELETE FROM users")
	database.DB.Exec("ALTER SEQUENCE users_id_seq RESTART WITH 1")
}

func seedUsers() {
	fmt.Println("👥 Creating users...")

	users := []struct {
		Email    string
		Password string
		Role     string
		IsActive bool
	}{
		// Admin users
		{"admin@tpu.ru", "admin123", "admin", true},
		{"superadmin@tpu.ru", "super123", "admin", true},

		// Tutor users
		{"ivanov.tutor@tpu.ru", "tutor123", "tutor", true},
		{"petrova.tutor@tpu.ru", "tutor123", "tutor", true},
		{"sidorov.tutor@tpu.ru", "tutor123", "tutor", true},
		{"kuznetsova.tutor@tpu.ru", "tutor123", "tutor", true},
		{"smirnov.tutor@tpu.ru", "tutor123", "tutor", true},

		// Student users
		{"student1@tpu.ru", "student123", "student", true},
		{"student2@tpu.ru", "student123", "student", true},
		{"student3@tpu.ru", "student123", "student", true},
		{"student4@tpu.ru", "student123", "student", true},
		{"student5@tpu.ru", "student123", "student", true},
		{"student6@tpu.ru", "student123", "student", true},
		{"student7@tpu.ru", "student123", "student", true},
		{"student8@tpu.ru", "student123", "student", true},
		{"student9@tpu.ru", "student123", "student", true},
		{"student10@tpu.ru", "student123", "student", true},

		// Inactive user for testing
		{"inactive.user@tpu.ru", "inactive123", "student", false},
	}

	for i, userData := range users {
		user := models.User{
			Email:    userData.Email,
			Role:     userData.Role,
			IsActive: userData.IsActive,
		}

		if err := user.HashPassword(userData.Password); err != nil {
			log.Printf("Failed to hash password for %s: %v", userData.Email, err)
			continue
		}

		if err := database.DB.Create(&user).Error; err != nil {
			log.Printf("Failed to create user %s: %v", userData.Email, err)
		} else {
			fmt.Printf("  ✓ Created user %d: %s (%s)\n", i+1, userData.Email, userData.Role)
		}
	}

	fmt.Printf("✅ Created %d users\n", len(users))
	fmt.Println("\n📝 Test Credentials:")
	fmt.Println("  Admin:   admin@tpu.ru / admin123")
	fmt.Println("  Tutor:   ivanov.tutor@tpu.ru / tutor123")
	fmt.Println("  Student: student1@tpu.ru / student123")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
