package handlers

import (
	"academic-service/database"
	"academic-service/models"

	"github.com/gofiber/fiber/v2"
)

func GetTrainingDirections(c *fiber.Ctx) error {
	// Фильтр по qualification_level_id согласно API_DOCUMENTATION.md
	qualificationLevelID := c.Query("qualification_level_id")

	query := database.DB.Preload("QualificationLevel")

	if qualificationLevelID != "" {
		query = query.Where("qualification_level_id = ?", qualificationLevelID)
	}

	var directions []models.TrainingDirection
	if err := query.Find(&directions).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch training directions",
		})
	}

	// Формируем ответ согласно документации с specializationsCount
	type TrainingDirectionResponse struct {
		ID                   uint64 `json:"id"`
		Name                 string `json:"name"`
		Code                 string `json:"code"`
		Duration             uint16 `json:"duration"`
		QualificationLevel   models.QualificationLevel `json:"qualificationLevel"`
		SpecializationsCount int    `json:"specializationsCount"`
	}

	response := make([]TrainingDirectionResponse, len(directions))
	for i, dir := range directions {
		// Подсчитываем количество специализаций
		var count int64
		database.DB.Model(&models.Specialization{}).Where("training_direction_id = ?", dir.ID).Count(&count)

		response[i] = TrainingDirectionResponse{
			ID:                   dir.ID,
			Name:                 dir.Name,
			Code:                 "", // TODO: добавить поле Code в модель TrainingDirection
			Duration:             dir.Duration,
			QualificationLevel:   dir.QualificationLevel,
			SpecializationsCount: int(count),
		}
	}

	return c.JSON(response)
}

func GetTrainingDirection(c *fiber.Ctx) error {
	id := c.Params("id")

	var direction models.TrainingDirection
	if err := database.DB.Preload("QualificationLevel").First(&direction, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Training direction not found",
		})
	}

	// Получаем специализации для этого направления
	var specializations []models.Specialization
	database.DB.Where("training_direction_id = ?", id).Find(&specializations)

	// Формируем массив специализаций согласно документации
	type SpecializationInfo struct {
		ID   uint64 `json:"id"`
		Name string `json:"name"`
	}

	specs := make([]SpecializationInfo, len(specializations))
	for i, spec := range specializations {
		specs[i] = SpecializationInfo{
			ID:   spec.ID,
			Name: spec.Name,
		}
	}

	return c.JSON(fiber.Map{
		"id":       direction.ID,
		"name":     direction.Name,
		"code":     "", // TODO: добавить поле
		"duration": direction.Duration,
		"qualificationLevel": fiber.Map{
			"id":   direction.QualificationLevel.ID,
			"name": direction.QualificationLevel.Name,
		},
		"specializations": specs,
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
