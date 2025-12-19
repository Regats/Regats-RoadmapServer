package handlers

import (
	"roadmap-service/database"
	"roadmap-service/models"

	"github.com/gofiber/fiber/v2"
)

func GetRoadmaps(c *fiber.Ctx) error {
	var roadmaps []models.Roadmap

	specializationID := c.Query("specialization_id")
	query := database.DB

	if specializationID != "" {
		query = query.Where("specialization_id = ?", specializationID)
	}

	if err := query.Preload("Nodes").Find(&roadmaps).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch roadmaps",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    roadmaps,
	})
}

func GetRoadmap(c *fiber.Ctx) error {
	id := c.Params("id")

	var roadmap models.Roadmap
	if err := database.DB.Preload("Nodes").First(&roadmap, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Roadmap not found",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    roadmap,
	})
}

func CreateRoadmap(c *fiber.Ctx) error {
	var roadmap models.Roadmap
	if err := c.BodyParser(&roadmap); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := database.DB.Create(&roadmap).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create roadmap",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    roadmap,
	})
}

func UpdateRoadmap(c *fiber.Ctx) error {
	id := c.Params("id")

	var roadmap models.Roadmap
	if err := database.DB.First(&roadmap, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Roadmap not found",
		})
	}

	if err := c.BodyParser(&roadmap); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	roadmap.Version++

	if err := database.DB.Save(&roadmap).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update roadmap",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    roadmap,
	})
}

func DeleteRoadmap(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := database.DB.Delete(&models.Roadmap{}, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete roadmap",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Roadmap deleted successfully",
	})
}

func PublishRoadmap(c *fiber.Ctx) error {
	id := c.Params("id")

	var roadmap models.Roadmap
	if err := database.DB.First(&roadmap, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Roadmap not found",
		})
	}

	roadmap.IsPublished = true
	if err := database.DB.Save(&roadmap).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to publish roadmap",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    roadmap,
	})
}
