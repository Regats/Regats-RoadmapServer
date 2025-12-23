package main

import (
	"log"
	"os"
	"roadmap-service/database"
	"roadmap-service/handlers"

	"github.com/gofiber/contrib/websocket"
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
	dbName := getEnv("DB_NAME", "roadmap_db")
	serverPort := getEnv("SERVER_PORT", "8083")

	if err := database.Connect(dbHost, dbPort, dbUser, dbPassword, dbName); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err := database.Migrate(); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	app := fiber.New(fiber.Config{
		AppName: "Roadmap Service v1.0",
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
			"service": "roadmap-service",
		})
	})

	api := app.Group("/api")

	// Roadmaps - работа по specializationId согласно API_DOCUMENTATION.md
	roadmaps := api.Group("/roadmaps")
	roadmaps.Get("/:specializationId", handlers.GetRoadmapBySpecialization)
	roadmaps.Put("/:specializationId", handlers.SaveRoadmap)
	roadmaps.Delete("/:specializationId", handlers.DeleteRoadmapBySpecialization)
	roadmaps.Get("/:specializationId/export", handlers.ExportRoadmap)

	// WebSocket для real-time collaboration
	app.Use("/ws", handlers.WebSocketUpgrade)
	app.Get("/ws/roadmap/:specializationId", websocket.New(handlers.WebSocketHandler))

	log.Printf("Roadmap Service starting on port %s", serverPort)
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
