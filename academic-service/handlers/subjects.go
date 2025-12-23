package handlers

import (
	"academic-service/database"
	"academic-service/models"

	"github.com/gofiber/fiber/v2"
)

func GetSubjects(c *fiber.Ctx) error {
	// Query parameters для фильтрации согласно API_DOCUMENTATION.md
	specializationID := c.Query("specialization_id")
	semester := c.Query("semester")
	relationTypeID := c.Query("relation_type_id")

	query := database.DB.Model(&models.Subject{})

	// Если есть фильтры, делаем JOIN с subject_specialization_relations
	if specializationID != "" || semester != "" || relationTypeID != "" {
		query = query.Joins("JOIN subject_specialization_relations ON subjects.id = subject_specialization_relations.subject_id")

		if specializationID != "" {
			query = query.Where("subject_specialization_relations.specialization_id = ?", specializationID)
		}
		if semester != "" {
			query = query.Where("subject_specialization_relations.semester = ?", semester)
		}
		if relationTypeID != "" {
			query = query.Where("subject_specialization_relations.relation_type_id = ?", relationTypeID)
		}

		query = query.Distinct()
	}

	var subjects []models.Subject
	if err := query.Find(&subjects).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch subjects",
		})
	}

	return c.JSON(subjects)
}

func GetSubject(c *fiber.Ctx) error {
	id := c.Params("id")

	var subject models.Subject
	if err := database.DB.First(&subject, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Subject not found",
		})
	}

	// Получаем связи со специализациями
	var relations []models.SubjectSpecializationRelation
	database.DB.Where("subject_id = ?", id).
		Preload("RelationType").
		Find(&relations)

	// Формируем массив specializations согласно API_DOCUMENTATION.md
	type SpecializationInfo struct {
		SpecializationID uint64 `json:"specializationId"`
		Semester         uint16 `json:"semester"`
		Credits          uint16 `json:"credits"`
		RelationType     string `json:"relationType"`
	}
	specializations := make([]SpecializationInfo, len(relations))
	for i, rel := range relations {
		specializations[i] = SpecializationInfo{
			SpecializationID: rel.SpecializationID,
			Semester:         rel.Semester,
			Credits:          rel.Credits,
			RelationType:     rel.RelationType.Code,
		}
	}

	// TODO: Получить tutors из user-service через HTTP запрос
	tutors := []interface{}{}

	return c.JSON(fiber.Map{
		"id":              subject.ID,
		"name":            subject.Name,
		"specializations": specializations,
		"tutors":          tutors,
	})
}

func CreateSubject(c *fiber.Ctx) error {
	var subject models.Subject
	if err := c.BodyParser(&subject); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := database.DB.Create(&subject).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create subject",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    subject,
	})
}

func UpdateSubject(c *fiber.Ctx) error {
	id := c.Params("id")

	var subject models.Subject
	if err := database.DB.First(&subject, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Subject not found",
		})
	}

	if err := c.BodyParser(&subject); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := database.DB.Save(&subject).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update subject",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    subject,
	})
}

func DeleteSubject(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := database.DB.Delete(&models.Subject{}, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete subject",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Subject deleted successfully",
	})
}
