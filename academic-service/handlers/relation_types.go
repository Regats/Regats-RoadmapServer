package handlers

import (
	"academic-service/database"
	"academic-service/models"

	"github.com/gofiber/fiber/v2"
)

func GetRelationTypes(c *fiber.Ctx) error {
	var relationTypes []models.RelationType

	if err := database.DB.Find(&relationTypes).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch relation types",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    relationTypes,
	})
}

func GetRelationType(c *fiber.Ctx) error {
	id := c.Params("id")

	var relationType models.RelationType
	if err := database.DB.First(&relationType, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Relation type not found",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    relationType,
	})
}

func CreateRelationType(c *fiber.Ctx) error {
	var relationType models.RelationType
	if err := c.BodyParser(&relationType); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := database.DB.Create(&relationType).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create relation type",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    relationType,
	})
}
