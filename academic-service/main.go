package main

import (
	"academic-service/database"
	"academic-service/handlers"
	"log"
	"os"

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
	dbName := getEnv("DB_NAME", "academic_db")
	serverPort := getEnv("SERVER_PORT", "8082")

	if err := database.Connect(dbHost, dbPort, dbUser, dbPassword, dbName); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err := database.Migrate(); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	app := fiber.New(fiber.Config{
		AppName: "Academic Service v1.0",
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
			"service": "academic-service",
		})
	})

	api := app.Group("/api")

	// Subjects
	subjects := api.Group("/subjects")
	subjects.Get("/", handlers.GetSubjects)
	subjects.Get("/:id", handlers.GetSubject)
	subjects.Post("/", handlers.CreateSubject)
	subjects.Put("/:id", handlers.UpdateSubject)
	subjects.Delete("/:id", handlers.DeleteSubject)

	// Specializations
	specializations := api.Group("/specializations")
	specializations.Get("/", handlers.GetSpecializations)
	specializations.Get("/:id", handlers.GetSpecialization)
	specializations.Post("/", handlers.CreateSpecialization)
	specializations.Put("/:id", handlers.UpdateSpecialization)
	specializations.Delete("/:id", handlers.DeleteSpecialization)

	// Training Directions
	trainingDirections := api.Group("/training-directions")
	trainingDirections.Get("/", handlers.GetTrainingDirections)
	trainingDirections.Get("/:id", handlers.GetTrainingDirection)
	trainingDirections.Post("/", handlers.CreateTrainingDirection)
	trainingDirections.Put("/:id", handlers.UpdateTrainingDirection)
	trainingDirections.Delete("/:id", handlers.DeleteTrainingDirection)

	// Relation Types
	relationTypes := api.Group("/relation-types")
	relationTypes.Get("/", handlers.GetRelationTypes)
	relationTypes.Get("/:id", handlers.GetRelationType)
	relationTypes.Post("/", handlers.CreateRelationType)

	log.Printf("Academic Service starting on port %s", serverPort)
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
