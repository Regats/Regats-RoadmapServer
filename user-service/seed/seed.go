package main

import (
	"fmt"
	"log"
	"os"

	"user-service/database"
	"user-service/models"

	"github.com/google/uuid"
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
	dbName := getEnv("DB_NAME", "user_db")

	// Connect to database
	if err := database.Connect(dbHost, dbPort, dbUser, dbPassword, dbName); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migration first
	if err := models.MigrateAll(database.DB); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	fmt.Println("🌱 Seeding User Service database...")

	// Clear existing data (optional)
	clearData()

	// Seed data in correct order (due to foreign keys)
	seedEngineeringSchools()
	seedDepartments()
	seedGroups()
	seedBaseTpuUsers()
	seedStudents()
	seedTutors()

	fmt.Println("✅ User Service seeding completed successfully!")
}

func clearData() {
	fmt.Println("🗑️  Clearing existing data...")
	database.DB.Exec("DELETE FROM students")
	database.DB.Exec("DELETE FROM tutors")
	database.DB.Exec("DELETE FROM base_tpu_users")
	database.DB.Exec("DELETE FROM groups")
	database.DB.Exec("DELETE FROM departments")
	database.DB.Exec("DELETE FROM engineering_schools")
}

func seedEngineeringSchools() {
	fmt.Println("🏫 Creating engineering schools...")

	schools := []models.EngineeringSchool{
		{Name: "Инженерная школа информационных технологий и робототехники"},
		{Name: "Инженерная школа ядерных технологий"},
		{Name: "Инженерная школа природных ресурсов"},
		{Name: "Инженерная школа новых производственных технологий"},
		{Name: "Инженерная школа энергетики"},
	}

	for i, school := range schools {
		if err := database.DB.Create(&school).Error; err != nil {
			log.Printf("Failed to create engineering school: %v", err)
		} else {
			fmt.Printf("  ✓ Created school %d: %s\n", i+1, school.Name)
		}
	}
}

func seedDepartments() {
	fmt.Println("🏛️  Creating departments...")

	departments := []models.Department{
		{Name: "Кафедра программной инженерии", EngineeringSchoolID: 1},
		{Name: "Кафедра информационных систем", EngineeringSchoolID: 1},
		{Name: "Кафедра компьютерных наук", EngineeringSchoolID: 1},
		{Name: "Кафедра кибербезопасности", EngineeringSchoolID: 1},
		{Name: "Кафедра искусственного интеллекта", EngineeringSchoolID: 1},
		{Name: "Кафедра ядерной физики", EngineeringSchoolID: 2},
		{Name: "Кафедра геологии и нефтегазового дела", EngineeringSchoolID: 3},
	}

	for i, dept := range departments {
		if err := database.DB.Create(&dept).Error; err != nil {
			log.Printf("Failed to create department: %v", err)
		} else {
			fmt.Printf("  ✓ Created department %d: %s\n", i+1, dept.Name)
		}
	}
}

func seedGroups() {
	fmt.Println("👥 Creating groups...")

	groups := []models.Group{
		{TrainingDirectionID: 1, Name: "8И11"},
		{TrainingDirectionID: 1, Name: "8И12"},
		{TrainingDirectionID: 1, Name: "8И13"},
		{TrainingDirectionID: 2, Name: "8И21"},
		{TrainingDirectionID: 2, Name: "8И22"},
		{TrainingDirectionID: 3, Name: "8И31"},
		{TrainingDirectionID: 3, Name: "8И32"},
		{TrainingDirectionID: 4, Name: "8И41"},
		{TrainingDirectionID: 5, Name: "8И51"},
		{TrainingDirectionID: 7, Name: "МАГ-21"},
		{TrainingDirectionID: 8, Name: "МАГ-31"},
	}

	for i, group := range groups {
		if err := database.DB.Create(&group).Error; err != nil {
			log.Printf("Failed to create group: %v", err)
		} else {
			fmt.Printf("  ✓ Created group %d: %s\n", i+1, group.Name)
		}
	}
}

func seedBaseTpuUsers() {
	fmt.Println("👤 Creating base TPU users...")

	users := []models.BaseTpuUser{
		// Students
		{UUID: uuid.New(), FirstName: "Иван", LastName: "Иванов", MiddleName: "Иванович", Login: "ivanov", Email: "student1@tpu.ru"},
		{UUID: uuid.New(), FirstName: "Мария", LastName: "Петрова", MiddleName: "Сергеевна", Login: "petrova", Email: "student2@tpu.ru"},
		{UUID: uuid.New(), FirstName: "Алексей", LastName: "Сидоров", MiddleName: "Петрович", Login: "sidorov", Email: "student3@tpu.ru"},
		{UUID: uuid.New(), FirstName: "Екатерина", LastName: "Смирнова", MiddleName: "Александровна", Login: "smirnova", Email: "student4@tpu.ru"},
		{UUID: uuid.New(), FirstName: "Дмитрий", LastName: "Кузнецов", MiddleName: "Викторович", Login: "kuznetsov", Email: "student5@tpu.ru"},
		{UUID: uuid.New(), FirstName: "Анна", LastName: "Попова", MiddleName: "Михайловна", Login: "popova", Email: "student6@tpu.ru"},
		{UUID: uuid.New(), FirstName: "Сергей", LastName: "Соколов", MiddleName: "Андреевич", Login: "sokolov", Email: "student7@tpu.ru"},
		{UUID: uuid.New(), FirstName: "Ольга", LastName: "Лебедева", MiddleName: "Игоревна", Login: "lebedeva", Email: "student8@tpu.ru"},
		{UUID: uuid.New(), FirstName: "Максим", LastName: "Козлов", MiddleName: "Дмитриевич", Login: "kozlov", Email: "student9@tpu.ru"},
		{UUID: uuid.New(), FirstName: "Татьяна", LastName: "Новикова", MiddleName: "Павловна", Login: "novikova", Email: "student10@tpu.ru"},

		// Tutors
		{UUID: uuid.New(), FirstName: "Владимир", LastName: "Иванов", MiddleName: "Петрович", Login: "v.ivanov", Email: "ivanov.tutor@tpu.ru"},
		{UUID: uuid.New(), FirstName: "Елена", LastName: "Петрова", MiddleName: "Александровна", Login: "e.petrova", Email: "petrova.tutor@tpu.ru"},
		{UUID: uuid.New(), FirstName: "Андрей", LastName: "Сидоров", MiddleName: "Николаевич", Login: "a.sidorov", Email: "sidorov.tutor@tpu.ru"},
		{UUID: uuid.New(), FirstName: "Наталья", LastName: "Кузнецова", MiddleName: "Валерьевна", Login: "n.kuznetsova", Email: "kuznetsova.tutor@tpu.ru"},
		{UUID: uuid.New(), FirstName: "Михаил", LastName: "Смирнов", MiddleName: "Сергеевич", Login: "m.smirnov", Email: "smirnov.tutor@tpu.ru"},
	}

	for i, user := range users {
		if err := database.DB.Create(&user).Error; err != nil {
			log.Printf("Failed to create base user: %v", err)
		} else {
			fmt.Printf("  ✓ Created user %d: %s %s (%s)\n", i+1, user.FirstName, user.LastName, user.Email)
		}
	}

	fmt.Printf("✅ Created %d base TPU users\n", len(users))
}

func seedStudents() {
	fmt.Println("🎓 Creating students...")

	// Get all base users for students
	var baseUsers []models.BaseTpuUser
	database.DB.Where("email LIKE ?", "student%@tpu.ru").Find(&baseUsers)

	if len(baseUsers) == 0 {
		log.Println("No base users found for students")
		return
	}

	students := []models.Student{
		{UUID: uuid.New(), BaseUserUUID: baseUsers[0].UUID, StudentIDNumber: "123001", EducationTypeID: 1, GroupID: 1},
		{UUID: uuid.New(), BaseUserUUID: baseUsers[1].UUID, StudentIDNumber: "123002", EducationTypeID: 1, GroupID: 1},
		{UUID: uuid.New(), BaseUserUUID: baseUsers[2].UUID, StudentIDNumber: "123003", EducationTypeID: 1, GroupID: 2},
		{UUID: uuid.New(), BaseUserUUID: baseUsers[3].UUID, StudentIDNumber: "123004", EducationTypeID: 1, GroupID: 2},
		{UUID: uuid.New(), BaseUserUUID: baseUsers[4].UUID, StudentIDNumber: "123005", EducationTypeID: 1, GroupID: 3},
		{UUID: uuid.New(), BaseUserUUID: baseUsers[5].UUID, StudentIDNumber: "123006", EducationTypeID: 1, GroupID: 4},
		{UUID: uuid.New(), BaseUserUUID: baseUsers[6].UUID, StudentIDNumber: "123007", EducationTypeID: 1, GroupID: 5},
		{UUID: uuid.New(), BaseUserUUID: baseUsers[7].UUID, StudentIDNumber: "123008", EducationTypeID: 1, GroupID: 6},
		{UUID: uuid.New(), BaseUserUUID: baseUsers[8].UUID, StudentIDNumber: "223001", EducationTypeID: 1, GroupID: 10},
		{UUID: uuid.New(), BaseUserUUID: baseUsers[9].UUID, StudentIDNumber: "223002", EducationTypeID: 1, GroupID: 11},
	}

	for i, student := range students {
		if err := database.DB.Create(&student).Error; err != nil {
			log.Printf("Failed to create student: %v", err)
		} else {
			fmt.Printf("  ✓ Created student %d: %s\n", i+1, student.StudentIDNumber)
		}
	}

	fmt.Printf("✅ Created %d students\n", len(students))
}

func seedTutors() {
	fmt.Println("👨‍🏫 Creating tutors...")

	// Get all base users for tutors
	var baseUsers []models.BaseTpuUser
	database.DB.Where("email LIKE ?", "%.tutor@tpu.ru").Find(&baseUsers)

	if len(baseUsers) == 0 {
		log.Println("No base users found for tutors")
		return
	}

	tutors := []models.Tutor{
		{UUID: uuid.New(), BaseUserUUID: baseUsers[0].UUID, PersonalWebsiteUrl: "https://profile.tpu.ru/ivanov"},
		{UUID: uuid.New(), BaseUserUUID: baseUsers[1].UUID, PersonalWebsiteUrl: "https://profile.tpu.ru/petrova"},
		{UUID: uuid.New(), BaseUserUUID: baseUsers[2].UUID, PersonalWebsiteUrl: "https://profile.tpu.ru/sidorov"},
		{UUID: uuid.New(), BaseUserUUID: baseUsers[3].UUID, PersonalWebsiteUrl: "https://profile.tpu.ru/kuznetsova"},
		{UUID: uuid.New(), BaseUserUUID: baseUsers[4].UUID, PersonalWebsiteUrl: "https://profile.tpu.ru/smirnov"},
	}

	for i, tutor := range tutors {
		if err := database.DB.Create(&tutor).Error; err != nil {
			log.Printf("Failed to create tutor: %v", err)
		} else {
			fmt.Printf("  ✓ Created tutor %d\n", i+1)
		}
	}

	fmt.Printf("✅ Created %d tutors\n", len(tutors))
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
