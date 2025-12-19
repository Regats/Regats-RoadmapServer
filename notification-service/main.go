package main

import (
	"log"
	"notification-service/database"
	"notification-service/handlers"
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
	dbName := getEnv("DB_NAME", "notification_db")
	serverPort := getEnv("SERVER_PORT", "8085")

	if err := database.Connect(dbHost, dbPort, dbUser, dbPassword, dbName); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err := database.Migrate(); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	app := fiber.New(fiber.Config{
		AppName: "Notification Service v1.0",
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
			"service": "notification-service",
		})
	})

	api := app.Group("/api")

	notifications := api.Group("/notifications")
	notifications.Get("/", handlers.GetNotifications)
	notifications.Get("/:id", handlers.GetNotification)
	notifications.Post("/", handlers.CreateNotification)
	notifications.Post("/:id/read", handlers.MarkAsRead)
	notifications.Post("/read-all", handlers.MarkAllAsRead)
	notifications.Delete("/:id", handlers.DeleteNotification)

	events := api.Group("/events")
	events.Get("/", handlers.GetEvents)
	events.Post("/", handlers.CreateEvent)

	email := api.Group("/email")
	email.Post("/send", handlers.SendEmail)
	email.Get("/logs", handlers.GetEmailLogs)

	log.Printf("Notification Service starting on port %s", serverPort)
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
