package handlers

import (
	"academic-service/database"
	"academic-service/models"

	"github.com/gofiber/fiber/v2"
)

func GetTrainingDirections(c *fiber.Ctx) error {
	var directions []models.TrainingDirection

	if err := database.DB.Preload("QualificationLevel").Find(&directions).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch training directions",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    directions,
	})
}

func GetTrainingDirection(c *fiber.Ctx) error {
	id := c.Params("id")

	var direction models.TrainingDirection
	if err := database.DB.Preload("QualificationLevel").First(&direction, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Training direction not found",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    direction,
	})
}

func CreateTrainingDirection(c *fiber.Ctx) error {
	var direction models.TrainingDirection
	if err := c.BodyParser(&direction); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := database.DB.Create(&direction).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create training direction",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    direction,
	})
}

func UpdateTrainingDirection(c *fiber.Ctx) error {
	id := c.Params("id")

	var direction models.TrainingDirection
	if err := database.DB.First(&direction, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Training direction not found",
		})
	}

	if err := c.BodyParser(&direction); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := database.DB.Save(&direction).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update training direction",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    direction,
	})
}

func DeleteTrainingDirection(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := database.DB.Delete(&models.TrainingDirection{}, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete training direction",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Training direction deleted successfully",
	})
}
