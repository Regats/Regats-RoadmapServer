package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"notification-service/database"
	"notification-service/models"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load("../.env"); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	// Get database configuration
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "notification_db")

	// Connect to database
	if err := database.Connect(dbHost, dbPort, dbUser, dbPassword, dbName); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migration first
	if err := models.MigrateAll(database.DB); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	fmt.Println("🌱 Seeding Notification Service database...")

	// Clear existing data (optional)
	clearData()

	// Seed data
	seedNotifications()
	seedEmailLogs()
	seedEvents()

	fmt.Println("✅ Notification Service seeding completed successfully!")
}

func clearData() {
	fmt.Println("🗑️  Clearing existing data...")
	database.DB.Exec("DELETE FROM notifications")
	database.DB.Exec("DELETE FROM email_logs")
	database.DB.Exec("DELETE FROM events")
	database.DB.Exec("ALTER SEQUENCE notifications_id_seq RESTART WITH 1")
	database.DB.Exec("ALTER SEQUENCE email_logs_id_seq RESTART WITH 1")
	database.DB.Exec("ALTER SEQUENCE events_id_seq RESTART WITH 1")
}

func seedNotifications() {
	fmt.Println("🔔 Creating notifications...")

	now := time.Now()
	notifications := []models.Notification{
		// Notifications for user 1 (student1@tpu.ru - ID from auth service)
		{
			UserID:    8,
			Type:      "roadmap_update",
			Title:     "Обновление учебного плана",
			Message:   "Ваш учебный план по специализации 'Разработка программного обеспечения' был обновлен",
			IsRead:    false,
			Metadata:  `{"roadmap_id": 1, "version": 2}`,
			CreatedAt: now.Add(-2 * time.Hour),
		},
		{
			UserID:    8,
			Type:      "grade",
			Title:     "Выставлена оценка",
			Message:   "По дисциплине 'Математический анализ' выставлена оценка: Отлично",
			IsRead:    true,
			Metadata:  `{"subject_id": 1, "grade": 5}`,
			CreatedAt: now.Add(-24 * time.Hour),
		},
		{
			UserID:    8,
			Type:      "assignment",
			Title:     "Новое задание",
			Message:   "Доступно новое задание по курсу 'Программирование на C++'. Срок сдачи: 25.12.2025",
			IsRead:    false,
			Metadata:  `{"subject_id": 5, "deadline": "2025-12-25"}`,
			CreatedAt: now.Add(-30 * time.Minute),
		},

		// Notifications for user 2 (student2@tpu.ru)
		{
			UserID:    9,
			Type:      "system",
			Title:     "Добро пожаловать!",
			Message:   "Добро пожаловать в систему управления учебными планами ТПУ",
			IsRead:    true,
			Metadata:  `{"type": "welcome"}`,
			CreatedAt: now.Add(-72 * time.Hour),
		},
		{
			UserID:    9,
			Type:      "roadmap_update",
			Title:     "Новый учебный план",
			Message:   "Для вас опубликован новый учебный план",
			IsRead:    false,
			Metadata:  `{"roadmap_id": 1}`,
			CreatedAt: now.Add(-1 * time.Hour),
		},

		// Notifications for user 3 (student3@tpu.ru)
		{
			UserID:    10,
			Type:      "reminder",
			Title:     "Напоминание о сроках",
			Message:   "До окончания регистрации на курсы осталось 3 дня",
			IsRead:    false,
			Metadata:  `{"deadline": "2025-12-23"}`,
			CreatedAt: now.Add(-3 * time.Hour),
		},
		{
			UserID:    10,
			Type:      "exam",
			Title:     "Расписание экзаменов",
			Message:   "Опубликовано расписание экзаменационной сессии",
			IsRead:    false,
			Metadata:  `{"semester": 1}`,
			CreatedAt: now.Add(-5 * time.Hour),
		},

		// Notifications for tutor (user 11 - ivanov.tutor@tpu.ru)
		{
			UserID:    11,
			Type:      "system",
			Title:     "Новый студент",
			Message:   "К вашей группе добавлен новый студент",
			IsRead:    true,
			Metadata:  `{"student_id": 1, "group_id": 1}`,
			CreatedAt: now.Add(-48 * time.Hour),
		},
		{
			UserID:    11,
			Type:      "assignment",
			Title:     "Проверка работ",
			Message:   "5 студентов сдали работы на проверку",
			IsRead:    false,
			Metadata:  `{"subject_id": 5, "count": 5}`,
			CreatedAt: now.Add(-6 * time.Hour),
		},

		// Admin notification (user 1 - admin@tpu.ru)
		{
			UserID:    1,
			Type:      "system",
			Title:     "Системное уведомление",
			Message:   "Запланировано техническое обслуживание системы 25.12.2025",
			IsRead:    false,
			Metadata:  `{"maintenance_date": "2025-12-25", "duration": "2 hours"}`,
			CreatedAt: now.Add(-12 * time.Hour),
		},
	}

	for i, notification := range notifications {
		if err := database.DB.Create(&notification).Error; err != nil {
			log.Printf("Failed to create notification: %v", err)
		} else {
			status := "unread"
			if notification.IsRead {
				status = "read"
			}
			fmt.Printf("  ✓ Created notification %d: %s (%s)\n", i+1, notification.Title, status)
		}
	}

	fmt.Printf("✅ Created %d notifications\n", len(notifications))
}

func seedEmailLogs() {
	fmt.Println("📧 Creating email logs...")

	now := time.Now()
	emailLogs := []models.EmailLog{
		{
			To:        "student1@tpu.ru",
			Subject:   "Добро пожаловать в систему",
			Body:      "Здравствуйте! Вы успешно зарегистрированы в системе управления учебными планами ТПУ.",
			Status:    "sent",
			SentAt:    now.Add(-72 * time.Hour),
			CreatedAt: now.Add(-72 * time.Hour),
		},
		{
			To:        "student2@tpu.ru",
			Subject:   "Добро пожаловать в систему",
			Body:      "Здравствуйте! Вы успешно зарегистрированы в системе управления учебными планами ТПУ.",
			Status:    "sent",
			SentAt:    now.Add(-72 * time.Hour),
			CreatedAt: now.Add(-72 * time.Hour),
		},
		{
			To:        "student1@tpu.ru",
			Subject:   "Обновление учебного плана",
			Body:      "Ваш учебный план был обновлен. Пожалуйста, ознакомьтесь с изменениями.",
			Status:    "sent",
			SentAt:    now.Add(-24 * time.Hour),
			CreatedAt: now.Add(-24 * time.Hour),
		},
		{
			To:        "ivanov.tutor@tpu.ru",
			Subject:   "Новые работы на проверку",
			Body:      "У вас есть 5 новых работ студентов на проверку.",
			Status:    "sent",
			SentAt:    now.Add(-6 * time.Hour),
			CreatedAt: now.Add(-6 * time.Hour),
		},
		{
			To:        "admin@tpu.ru",
			Subject:   "Ежедневный отчет системы",
			Body:      "Системный отчет за 19.12.2025. Всего активных пользователей: 17. Новых регистраций: 2.",
			Status:    "sent",
			SentAt:    now.Add(-12 * time.Hour),
			CreatedAt: now.Add(-12 * time.Hour),
		},
		{
			To:        "student3@tpu.ru",
			Subject:   "Напоминание о регистрации",
			Body:      "До окончания регистрации на курсы осталось 3 дня. Не забудьте зарегистрироваться!",
			Status:    "sent",
			SentAt:    now.Add(-3 * time.Hour),
			CreatedAt: now.Add(-3 * time.Hour),
		},
		{
			To:        "student10@tpu.ru",
			Subject:   "Приглашение в систему",
			Body:      "Вы приглашены присоединиться к системе управления учебными планами ТПУ.",
			Status:    "failed",
			Error:     "SMTP connection timeout",
			SentAt:    now.Add(-1 * time.Hour),
			CreatedAt: now.Add(-1 * time.Hour),
		},
	}

	for i, emailLog := range emailLogs {
		if err := database.DB.Create(&emailLog).Error; err != nil {
			log.Printf("Failed to create email log: %v", err)
		} else {
			fmt.Printf("  ✓ Created email log %d: To %s - %s\n", i+1, emailLog.To, emailLog.Status)
		}
	}

	fmt.Printf("✅ Created %d email logs\n", len(emailLogs))
}

func seedEvents() {
	fmt.Println("📊 Creating events...")

	now := time.Now()
	events := []models.Event{
		{
			EventType: "user.registered",
			EntityID:  8,
			UserID:    8,
			Data:      `{"email": "student1@tpu.ru", "role": "student"}`,
			CreatedAt: now.Add(-72 * time.Hour),
		},
		{
			EventType: "user.registered",
			EntityID:  9,
			UserID:    9,
			Data:      `{"email": "student2@tpu.ru", "role": "student"}`,
			CreatedAt: now.Add(-72 * time.Hour),
		},
		{
			EventType: "roadmap.created",
			EntityID:  1,
			UserID:    1,
			Data:      `{"title": "Учебный план: Разработка программного обеспечения", "specialization_id": 1}`,
			CreatedAt: now.Add(-48 * time.Hour),
		},
		{
			EventType: "roadmap.published",
			EntityID:  1,
			UserID:    1,
			Data:      `{"roadmap_id": 1, "version": 1}`,
			CreatedAt: now.Add(-36 * time.Hour),
		},
		{
			EventType: "roadmap.updated",
			EntityID:  1,
			UserID:    1,
			Data:      `{"roadmap_id": 1, "version": 2, "changes": "Added new subjects"}`,
			CreatedAt: now.Add(-24 * time.Hour),
		},
		{
			EventType: "user.login",
			EntityID:  8,
			UserID:    8,
			Data:      `{"ip": "192.168.1.100", "user_agent": "Mozilla/5.0"}`,
			CreatedAt: now.Add(-12 * time.Hour),
		},
		{
			EventType: "user.login",
			EntityID:  11,
			UserID:    11,
			Data:      `{"ip": "192.168.1.101", "user_agent": "Mozilla/5.0"}`,
			CreatedAt: now.Add(-8 * time.Hour),
		},
		{
			EventType: "grade.assigned",
			EntityID:  1,
			UserID:    11,
			Data:      `{"student_id": 8, "subject_id": 1, "grade": 5}`,
			CreatedAt: now.Add(-6 * time.Hour),
		},
		{
			EventType: "assignment.created",
			EntityID:  1,
			UserID:    11,
			Data:      `{"subject_id": 5, "title": "Курсовой проект", "deadline": "2025-12-25"}`,
			CreatedAt: now.Add(-4 * time.Hour),
		},
		{
			EventType: "notification.sent",
			EntityID:  1,
			UserID:    8,
			Data:      `{"notification_id": 1, "type": "roadmap_update"}`,
			CreatedAt: now.Add(-2 * time.Hour),
		},
		{
			EventType: "user.profile.updated",
			EntityID:  8,
			UserID:    8,
			Data:      `{"fields_updated": ["first_name", "phone"]}`,
			CreatedAt: now.Add(-1 * time.Hour),
		},
	}

	for i, event := range events {
		if err := database.DB.Create(&event).Error; err != nil {
			log.Printf("Failed to create event: %v", err)
		} else {
			fmt.Printf("  ✓ Created event %d: %s (entity: %d)\n", i+1, event.EventType, event.EntityID)
		}
	}

	fmt.Printf("✅ Created %d events\n", len(events))
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
