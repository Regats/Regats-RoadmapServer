package handlers

import (
	"log"
	"notification-service/database"
	"notification-service/models"
	"time"

	"github.com/gofiber/fiber/v2"
)

func SendEmail(c *fiber.Ctx) error {
	var req struct {
		To      string `json:"to"`
		Subject string `json:"subject"`
		Body    string `json:"body"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	emailLog := models.EmailLog{
		To:      req.To,
		Subject: req.Subject,
		Body:    req.Body,
		Status:  "pending",
	}

	status := "sent"
	errorMsg := ""

	log.Printf("Simulating email send to %s: %s", req.To, req.Subject)

	emailLog.Status = status
	emailLog.Error = errorMsg
	emailLog.SentAt = time.Now()

	if err := database.DB.Create(&emailLog).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to log email",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Email sent successfully (simulated)",
		"data":    emailLog,
	})
}

func GetEmailLogs(c *fiber.Ctx) error {
	var logs []models.EmailLog

	if err := database.DB.Order("created_at DESC").Limit(100).Find(&logs).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch email logs",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    logs,
	})
}
