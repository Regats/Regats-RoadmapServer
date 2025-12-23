package handlers

import (
	"auth-service/database"
	"auth-service/models"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// extractUserIDFromToken - вспомогательная функция для извлечения user_id из JWT
func extractUserIDFromToken(c *fiber.Ctx) (uint, error) {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return 0, fiber.NewError(fiber.StatusUnauthorized, "Missing authorization header")
	}

	tokenString := strings.Replace(authHeader, "Bearer ", "", 1)

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return JWTSecret, nil
	})

	if err != nil || !token.Valid {
		return 0, fiber.NewError(fiber.StatusUnauthorized, "Invalid token")
	}

	return claims.UserID, nil
}

// GetCurrentUser - GET /api/users/me согласно API_DOCUMENTATION.md
func GetCurrentUser(c *fiber.Ctx) error {
	userID, err := extractUserIDFromToken(c)
	if err != nil {
		return err
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	// TODO: Получить group из user-service через HTTP запрос
	// TODO: Сформировать permissions на основе роли

	return c.JSON(fiber.Map{
		"id":         user.ID,
		"email":      user.Email,
		"firstName":  "", // TODO: добавить поля в модель User
		"lastName":   "", // TODO: добавить поля в модель User
		"middleName": "", // TODO: добавить поля в модель User
		"role":       user.Role,
		"group":      nil, // TODO: получить из user-service
		"permissions": []string{"view_roadmaps", "export_roadmaps"}, // TODO: определить на основе роли
	})
}

// GetUserById - GET /api/users/:id согласно API_DOCUMENTATION.md (admin/planner only)
func GetUserById(c *fiber.Ctx) error {
	// TODO: Проверить роль пользователя (только admin/planner)
	userID := c.Params("id")

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	return c.JSON(fiber.Map{
		"id":         user.ID,
		"email":      user.Email,
		"firstName":  "", // TODO: добавить поля в модель User
		"lastName":   "", // TODO: добавить поля в модель User
		"middleName": "", // TODO: добавить поля в модель User
		"role":       user.Role,
		"createdAt":  user.CreatedAt,
		"updatedAt":  user.UpdatedAt,
	})
}

// UpdateUser - PUT /api/users/:id согласно API_DOCUMENTATION.md
func UpdateUser(c *fiber.Ctx) error {
	// TODO: Проверить что пользователь обновляет свой профиль или имеет права admin
	userID := c.Params("id")

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	var updateData struct {
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		Email     string `json:"email"`
	}

	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// TODO: Обновить firstName, lastName когда они будут добавлены в модель
	if updateData.Email != "" {
		user.Email = updateData.Email
	}

	if err := database.DB.Save(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update user",
		})
	}

	return c.JSON(fiber.Map{
		"id":        user.ID,
		"email":     user.Email,
		"firstName": "", // TODO
		"lastName":  "", // TODO
		"updatedAt": user.UpdatedAt,
	})
}
