package main

import (
	"fmt"
	"log"
	"os"

	"academic-service/database"
	"academic-service/models"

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
	dbName := getEnv("DB_NAME", "academic_db")

	// Connect to database
	if err := database.Connect(dbHost, dbPort, dbUser, dbPassword, dbName); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migration first
	if err := models.MigrateAll(database.DB); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	fmt.Println("🌱 Seeding Academic Service database...")

	// Clear existing data (optional)
	clearData()

	// Seed data in correct order (due to foreign keys)
	seedQualificationLevels()
	seedEducationTypes()
	seedTrainingDirections()
	seedSpecializations()
	seedSubjects()
	seedRelationTypes()
	seedSubjectSpecializationRelations()

	fmt.Println("✅ Academic Service seeding completed successfully!")
}

func clearData() {
	fmt.Println("🗑️  Clearing existing data...")
	database.DB.Exec("DELETE FROM subject_specialization_relations")
	database.DB.Exec("DELETE FROM subjects")
	database.DB.Exec("DELETE FROM relation_types")
	database.DB.Exec("DELETE FROM specializations")
	database.DB.Exec("DELETE FROM training_directions")
	database.DB.Exec("DELETE FROM education_types")
	database.DB.Exec("DELETE FROM qualification_levels")
}

func seedQualificationLevels() {
	fmt.Println("🎓 Creating qualification levels...")

	levels := []models.QualificationLevel{
		{Name: "Бакалавриат"},
		{Name: "Магистратура"},
		{Name: "Специалитет"},
		{Name: "Аспирантура"},
	}

	for i, level := range levels {
		if err := database.DB.Create(&level).Error; err != nil {
			log.Printf("Failed to create qualification level: %v", err)
		} else {
			fmt.Printf("  ✓ Created level %d: %s\n", i+1, level.Name)
		}
	}
}

func seedEducationTypes() {
	fmt.Println("📚 Creating education types...")

	types := []models.EducationType{
		{Name: "Очная"},
		{Name: "Заочная"},
		{Name: "Очно-заочная"},
		{Name: "Дистанционная"},
	}

	for i, eduType := range types {
		if err := database.DB.Create(&eduType).Error; err != nil {
			log.Printf("Failed to create education type: %v", err)
		} else {
			fmt.Printf("  ✓ Created type %d: %s\n", i+1, eduType.Name)
		}
	}
}

func seedTrainingDirections() {
	fmt.Println("🎯 Creating training directions...")

	directions := []models.TrainingDirection{
		{Name: "Информатика и вычислительная техника", Duration: 4, QualificationLevelID: 1},
		{Name: "Программная инженерия", Duration: 4, QualificationLevelID: 1},
		{Name: "Информационные системы и технологии", Duration: 4, QualificationLevelID: 1},
		{Name: "Прикладная математика и информатика", Duration: 4, QualificationLevelID: 1},
		{Name: "Бизнес-информатика", Duration: 4, QualificationLevelID: 1},
		{Name: "Информационная безопасность", Duration: 5, QualificationLevelID: 3},
		{Name: "Искусственный интеллект", Duration: 2, QualificationLevelID: 2},
		{Name: "Data Science и машинное обучение", Duration: 2, QualificationLevelID: 2},
	}

	for i, direction := range directions {
		if err := database.DB.Create(&direction).Error; err != nil {
			log.Printf("Failed to create training direction: %v", err)
		} else {
			fmt.Printf("  ✓ Created direction %d: %s\n", i+1, direction.Name)
		}
	}
}

func seedSpecializations() {
	fmt.Println("🔬 Creating specializations...")

	specializations := []models.Specialization{
		{Name: "Разработка программного обеспечения", TrainingDirectionID: 1},
		{Name: "Системное программирование", TrainingDirectionID: 1},
		{Name: "Веб-разработка", TrainingDirectionID: 2},
		{Name: "Мобильная разработка", TrainingDirectionID: 2},
		{Name: "Разработка игр", TrainingDirectionID: 2},
		{Name: "Базы данных и хранилища данных", TrainingDirectionID: 3},
		{Name: "Корпоративные информационные системы", TrainingDirectionID: 3},
		{Name: "Анализ данных", TrainingDirectionID: 4},
		{Name: "Машинное обучение", TrainingDirectionID: 4},
		{Name: "Цифровая трансформация бизнеса", TrainingDirectionID: 5},
		{Name: "Защита информации", TrainingDirectionID: 6},
		{Name: "Глубокое обучение", TrainingDirectionID: 7},
		{Name: "Компьютерное зрение", TrainingDirectionID: 7},
		{Name: "Обработка естественного языка", TrainingDirectionID: 8},
	}

	for i, spec := range specializations {
		if err := database.DB.Create(&spec).Error; err != nil {
			log.Printf("Failed to create specialization: %v", err)
		} else {
			fmt.Printf("  ✓ Created specialization %d: %s\n", i+1, spec.Name)
		}
	}
}

func seedSubjects() {
	fmt.Println("📖 Creating subjects...")

	subjects := []models.Subject{
		{Name: "Математический анализ"},
		{Name: "Линейная алгебра"},
		{Name: "Дискретная математика"},
		{Name: "Теория вероятностей и математическая статистика"},
		{Name: "Программирование на C++"},
		{Name: "Программирование на Python"},
		{Name: "Программирование на Java"},
		{Name: "Алгоритмы и структуры данных"},
		{Name: "Базы данных"},
		{Name: "Операционные системы"},
		{Name: "Компьютерные сети"},
		{Name: "Веб-технологии"},
		{Name: "Мобильная разработка"},
		{Name: "Объектно-ориентированное программирование"},
		{Name: "Функциональное программирование"},
		{Name: "Машинное обучение"},
		{Name: "Глубокое обучение"},
		{Name: "Компьютерное зрение"},
		{Name: "Обработка естественного языка"},
		{Name: "Разработка игр"},
		{Name: "Архитектура программного обеспечения"},
		{Name: "Проектирование информационных систем"},
		{Name: "Тестирование программного обеспечения"},
		{Name: "DevOps и CI/CD"},
		{Name: "Облачные технологии"},
		{Name: "Информационная безопасность"},
		{Name: "Криптография"},
		{Name: "Анализ больших данных"},
		{Name: "Бизнес-аналитика"},
		{Name: "Управление IT-проектами"},
	}

	for i, subject := range subjects {
		if err := database.DB.Create(&subject).Error; err != nil {
			log.Printf("Failed to create subject: %v", err)
		} else {
			fmt.Printf("  ✓ Created subject %d: %s\n", i+1, subject.Name)
		}
	}
}

func seedRelationTypes() {
	fmt.Println("🔗 Creating relation types...")

	relationTypes := []models.RelationType{
		{Code: "CORE", Name: "Обязательная дисциплина"},
		{Code: "ELECTIVE", Name: "Дисциплина по выбору"},
		{Code: "PRACTICE", Name: "Практика"},
		{Code: "PROJECT", Name: "Курсовой проект"},
		{Code: "THESIS", Name: "Дипломная работа"},
	}

	for i, relType := range relationTypes {
		if err := database.DB.Create(&relType).Error; err != nil {
			log.Printf("Failed to create relation type: %v", err)
		} else {
			fmt.Printf("  ✓ Created relation type %d: %s\n", i+1, relType.Name)
		}
	}
}

func seedSubjectSpecializationRelations() {
	fmt.Println("🔀 Creating subject-specialization relations...")

	relations := []models.SubjectSpecializationRelation{
		// Разработка программного обеспечения (SpecializationID: 1)
		{SubjectID: 1, SpecializationID: 1, RelationTypeID: 1, Semester: 1, Credits: 6},
		{SubjectID: 2, SpecializationID: 1, RelationTypeID: 1, Semester: 1, Credits: 5},
		{SubjectID: 5, SpecializationID: 1, RelationTypeID: 1, Semester: 1, Credits: 5},
		{SubjectID: 8, SpecializationID: 1, RelationTypeID: 1, Semester: 2, Credits: 6},
		{SubjectID: 14, SpecializationID: 1, RelationTypeID: 1, Semester: 3, Credits: 5},
		{SubjectID: 21, SpecializationID: 1, RelationTypeID: 1, Semester: 4, Credits: 5},
		{SubjectID: 23, SpecializationID: 1, RelationTypeID: 1, Semester: 5, Credits: 4},

		// Веб-разработка (SpecializationID: 3)
		{SubjectID: 6, SpecializationID: 3, RelationTypeID: 1, Semester: 1, Credits: 5},
		{SubjectID: 12, SpecializationID: 3, RelationTypeID: 1, Semester: 2, Credits: 6},
		{SubjectID: 9, SpecializationID: 3, RelationTypeID: 1, Semester: 3, Credits: 5},
		{SubjectID: 24, SpecializationID: 3, RelationTypeID: 1, Semester: 4, Credits: 4},
		{SubjectID: 25, SpecializationID: 3, RelationTypeID: 2, Semester: 5, Credits: 3},

		// Машинное обучение (SpecializationID: 9)
		{SubjectID: 1, SpecializationID: 9, RelationTypeID: 1, Semester: 1, Credits: 6},
		{SubjectID: 2, SpecializationID: 9, RelationTypeID: 1, Semester: 1, Credits: 5},
		{SubjectID: 4, SpecializationID: 9, RelationTypeID: 1, Semester: 2, Credits: 6},
		{SubjectID: 6, SpecializationID: 9, RelationTypeID: 1, Semester: 2, Credits: 5},
		{SubjectID: 16, SpecializationID: 9, RelationTypeID: 1, Semester: 3, Credits: 6},
		{SubjectID: 17, SpecializationID: 9, RelationTypeID: 1, Semester: 4, Credits: 6},
		{SubjectID: 28, SpecializationID: 9, RelationTypeID: 2, Semester: 5, Credits: 4},

		// Информационная безопасность (SpecializationID: 11)
		{SubjectID: 5, SpecializationID: 11, RelationTypeID: 1, Semester: 1, Credits: 5},
		{SubjectID: 10, SpecializationID: 11, RelationTypeID: 1, Semester: 2, Credits: 5},
		{SubjectID: 11, SpecializationID: 11, RelationTypeID: 1, Semester: 3, Credits: 5},
		{SubjectID: 26, SpecializationID: 11, RelationTypeID: 1, Semester: 4, Credits: 6},
		{SubjectID: 27, SpecializationID: 11, RelationTypeID: 1, Semester: 5, Credits: 6},
	}

	for i, relation := range relations {
		if err := database.DB.Create(&relation).Error; err != nil {
			log.Printf("Failed to create subject-specialization relation: %v", err)
		} else {
			fmt.Printf("  ✓ Created relation %d\n", i+1)
		}
	}

	fmt.Printf("✅ Created %d subject-specialization relations\n", len(relations))
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
