package main

import (
	"log"
	"os"
	"user-service/database"
	"user-service/handlers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "Regats2048")
	dbName := getEnv("DB_NAME", "user_db")
	serverPort := getEnv("SERVER_PORT", "8084")

	if err := database.Connect(dbHost, dbPort, dbUser, dbPassword, dbName); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err := database.Migrate(); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	app := fiber.New(fiber.Config{
		AppName: "User Management Service v1.0",
	})

	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:5173,http://localhost:5174,http://localhost:5175",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: true,
	}))

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "user-service",
		})
	})

	api := app.Group("/api")

	students := api.Group("/students")
	students.Get("/", handlers.GetStudents)
	students.Get("/:uuid", handlers.GetStudent)
	students.Post("/", handlers.CreateStudent)
	students.Put("/:uuid", handlers.UpdateStudent)
	students.Delete("/:uuid", handlers.DeleteStudent)

	tutors := api.Group("/tutors")
	tutors.Get("/", handlers.GetTutors)
	tutors.Get("/:uuid", handlers.GetTutor)
	tutors.Post("/", handlers.CreateTutor)
	tutors.Put("/:uuid", handlers.UpdateTutor)
	tutors.Delete("/:uuid", handlers.DeleteTutor)

	groups := api.Group("/groups")
	groups.Get("/", handlers.GetGroups)
	groups.Get("/:id", handlers.GetGroup)
	groups.Post("/", handlers.CreateGroup)
	groups.Put("/:id", handlers.UpdateGroup)
	groups.Delete("/:id", handlers.DeleteGroup)

	log.Printf("User Management Service starting on port %s", serverPort)
	if err := app.Listen(":" + serverPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
