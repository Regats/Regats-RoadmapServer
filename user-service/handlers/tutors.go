package handlers

import (
	"user-service/database"
	"user-service/models"

	"github.com/gofiber/fiber/v2"
)

func GetTutors(c *fiber.Ctx) error {
	var tutors []models.Tutor

	if err := database.DB.Preload("BaseUser").Find(&tutors).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch tutors",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    tutors,
	})
}

func GetTutor(c *fiber.Ctx) error {
	uuid := c.Params("uuid")

	var tutor models.Tutor
	if err := database.DB.Preload("BaseUser").Where("uuid = ?", uuid).First(&tutor).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Tutor not found",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    tutor,
	})
}

func CreateTutor(c *fiber.Ctx) error {
	var tutor models.Tutor
	if err := c.BodyParser(&tutor); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := database.DB.Create(&tutor).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create tutor",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    tutor,
	})
}

func UpdateTutor(c *fiber.Ctx) error {
	uuid := c.Params("uuid")

	var tutor models.Tutor
	if err := database.DB.Where("uuid = ?", uuid).First(&tutor).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Tutor not found",
		})
	}

	if err := c.BodyParser(&tutor); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := database.DB.Save(&tutor).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update tutor",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    tutor,
	})
}

func DeleteTutor(c *fiber.Ctx) error {
	uuid := c.Params("uuid")

	if err := database.DB.Where("uuid = ?", uuid).Delete(&models.Tutor{}).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete tutor",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Tutor deleted successfully",
	})
}
