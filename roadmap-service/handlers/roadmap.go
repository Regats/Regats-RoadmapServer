package handlers

import (
	"roadmap-service/database"
	"roadmap-service/models"
	"time"

	"github.com/gofiber/fiber/v2"
)

// GetRoadmapBySpecialization - получить roadmap для специализации
func GetRoadmapBySpecialization(c *fiber.Ctx) error {
	specializationID := c.Params("specializationId")

	var roadmap models.Roadmap
	if err := database.DB.Where("specialization_id = ?", specializationID).
		Preload("Nodes").First(&roadmap).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Roadmap not found for this specialization",
		})
	}

	// Формируем ответ согласно API_DOCUMENTATION.md
	response := fiber.Map{
		"roadmapId":        roadmap.ID,
		"specializationId": roadmap.SpecializationID,
		"parts":            roadmap.Nodes,  // parts - это nodes
		"edges":            []interface{}{}, // edges можно добавить позже
	}

	return c.JSON(response)
}

// SaveRoadmap - создать или обновить roadmap по specializationId
func SaveRoadmap(c *fiber.Ctx) error {
	specializationID := c.Params("specializationId")

	var req struct {
		Parts []interface{} `json:"parts"`
		Edges []interface{} `json:"edges"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Ищем существующий roadmap для этой специализации
	var roadmap models.Roadmap
	err := database.DB.Where("specialization_id = ?", specializationID).First(&roadmap).Error

	if err != nil {
		// Создаем новый roadmap
		roadmap = models.Roadmap{
			SpecializationID: 0, // Нужно преобразовать specializationID из string в uint64
			Title:            "",
			Description:      "",
			Version:          1,
			IsPublished:      false,
		}

		if err := database.DB.Create(&roadmap).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to create roadmap",
			})
		}
	} else {
		// Обновляем существующий roadmap
		roadmap.Version++

		if err := database.DB.Save(&roadmap).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to update roadmap",
			})
		}
	}

	return c.JSON(fiber.Map{
		"message":    "Roadmap saved successfully",
		"roadmapId":  roadmap.ID,
		"nodesCount": len(req.Parts),
		"edgesCount": len(req.Edges),
	})
}

// DeleteRoadmapBySpecialization - удалить roadmap по specializationId
func DeleteRoadmapBySpecialization(c *fiber.Ctx) error {
	specializationID := c.Params("specializationId")

	var roadmap models.Roadmap
	if err := database.DB.Where("specialization_id = ?", specializationID).First(&roadmap).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Roadmap not found for this specialization",
		})
	}

	if err := database.DB.Delete(&roadmap).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete roadmap",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Roadmap deleted successfully",
	})
}

// ExportRoadmap - экспортировать roadmap для генерации PDF/PNG
func ExportRoadmap(c *fiber.Ctx) error {
	specializationID := c.Params("specializationId")

	var roadmap models.Roadmap
	if err := database.DB.Where("specialization_id = ?", specializationID).
		Preload("Nodes").First(&roadmap).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Roadmap not found for this specialization",
		})
	}

	response := fiber.Map{
		"specializationId":   roadmap.SpecializationID,
		"specializationName": "Название специализации", // Нужно получить из academic-service
		"data": fiber.Map{
			"parts": roadmap.Nodes,
			"edges": []interface{}{},
		},
		"metadata": fiber.Map{
			"exportedAt": time.Now().Format(time.RFC3339),
			"exportedBy": fiber.Map{
				"id":   1,
				"name": "User Name",
			},
		},
	}

	return c.JSON(response)
}
