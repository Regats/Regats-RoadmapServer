package handlers

import (
	"academic-service/database"
	"academic-service/models"

	"github.com/gofiber/fiber/v2"
)

func GetQualificationLevels(c *fiber.Ctx) error {
	var levels []models.QualificationLevel
	
	if err := database.DB.Find(&levels).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch qualification levels",
		})
	}
	
	return c.JSON(levels)
}
