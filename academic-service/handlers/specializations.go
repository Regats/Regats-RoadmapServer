package handlers

import (
	"academic-service/database"
	"academic-service/models"

	"github.com/gofiber/fiber/v2"
)

func GetSpecializations(c *fiber.Ctx) error {
	var specializations []models.Specialization

	if err := database.DB.Preload("TrainingDirection.QualificationLevel").Find(&specializations).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch specializations",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    specializations,
	})
}

func GetSpecialization(c *fiber.Ctx) error {
	id := c.Params("id")

	var specialization models.Specialization
	if err := database.DB.Preload("TrainingDirection.QualificationLevel").First(&specialization, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Specialization not found",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    specialization,
	})
}

func CreateSpecialization(c *fiber.Ctx) error {
	var specialization models.Specialization
	if err := c.BodyParser(&specialization); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := database.DB.Create(&specialization).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create specialization",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    specialization,
	})
}

func UpdateSpecialization(c *fiber.Ctx) error {
	id := c.Params("id")

	var specialization models.Specialization
	if err := database.DB.First(&specialization, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Specialization not found",
		})
	}

	if err := c.BodyParser(&specialization); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := database.DB.Save(&specialization).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update specialization",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    specialization,
	})
}

func DeleteSpecialization(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := database.DB.Delete(&models.Specialization{}, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete specialization",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Specialization deleted successfully",
	})
}
