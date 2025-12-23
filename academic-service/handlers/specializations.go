package handlers

import (
	"academic-service/database"
	"academic-service/models"

	"github.com/gofiber/fiber/v2"
)

func GetSpecializations(c *fiber.Ctx) error {
	// Фильтр по training_direction_id согласно API_DOCUMENTATION.md
	trainingDirectionID := c.Query("training_direction_id")

	query := database.DB.Preload("TrainingDirection.QualificationLevel")

	if trainingDirectionID != "" {
		query = query.Where("training_direction_id = ?", trainingDirectionID)
	}

	var specializations []models.Specialization
	if err := query.Find(&specializations).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch specializations",
		})
	}

	// Формируем ответ согласно документации
	type SpecializationResponse struct {
		ID                uint64 `json:"id"`
		Name              string `json:"name"`
		TrainingDirection struct {
			ID   uint64 `json:"id"`
			Name string `json:"name"`
			Code string `json:"code"`
		} `json:"trainingDirection"`
		HasRoadmap bool `json:"hasRoadmap"`
	}

	response := make([]SpecializationResponse, len(specializations))
	for i, spec := range specializations {
		response[i] = SpecializationResponse{
			ID:   spec.ID,
			Name: spec.Name,
			TrainingDirection: struct {
				ID   uint64 `json:"id"`
				Name string `json:"name"`
				Code string `json:"code"`
			}{
				ID:   spec.TrainingDirection.ID,
				Name: spec.TrainingDirection.Name,
				Code: "", // TODO: добавить поле Code в TrainingDirection модель
			},
			HasRoadmap: false, // TODO: проверить в roadmap-service через HTTP запрос
		}
	}

	return c.JSON(response)
}

func GetSpecialization(c *fiber.Ctx) error {
	id := c.Params("id")

	var specialization models.Specialization
	if err := database.DB.Preload("TrainingDirection.QualificationLevel").First(&specialization, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Specialization not found",
		})
	}

	// Получаем subjects для этой специализации
	var relations []models.SubjectSpecializationRelation
	database.DB.Where("specialization_id = ?", id).
		Preload("Subject").
		Preload("RelationType").
		Find(&relations)

	// Формируем массив subjects согласно документации
	type SubjectInfo struct {
		ID           uint64 `json:"id"`
		Name         string `json:"name"`
		Semester     uint16 `json:"semester"`
		Credits      uint16 `json:"credits"`
		RelationType struct {
			Code string `json:"code"`
			Name string `json:"name"`
		} `json:"relationType"`
	}

	subjects := make([]SubjectInfo, len(relations))
	for i, rel := range relations {
		subjects[i] = SubjectInfo{
			ID:       rel.Subject.ID,
			Name:     rel.Subject.Name,
			Semester: rel.Semester,
			Credits:  rel.Credits,
			RelationType: struct {
				Code string `json:"code"`
				Name string `json:"name"`
			}{
				Code: rel.RelationType.Code,
				Name: rel.RelationType.Name,
			},
		}
	}

	return c.JSON(fiber.Map{
		"id":   specialization.ID,
		"name": specialization.Name,
		"trainingDirection": fiber.Map{
			"id":       specialization.TrainingDirection.ID,
			"name":     specialization.TrainingDirection.Name,
			"code":     "", // TODO: добавить поле
			"duration": specialization.TrainingDirection.Duration,
		},
		"subjects": subjects,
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
