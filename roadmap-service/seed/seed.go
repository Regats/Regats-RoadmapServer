package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"roadmap-service/database"
	"roadmap-service/models"

	"github.com/joho/godotenv"
	"gorm.io/datatypes"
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
	dbName := getEnv("DB_NAME", "roadmap_db")

	// Connect to database
	if err := database.Connect(dbHost, dbPort, dbUser, dbPassword, dbName); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migration first
	if err := models.MigrateAll(database.DB); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	fmt.Println("🌱 Seeding Roadmap Service database...")

	// Clear existing data (optional)
	clearData()

	// Seed roadmaps
	seedRoadmaps()

	fmt.Println("✅ Roadmap Service seeding completed successfully!")
}

func clearData() {
	fmt.Println("🗑️  Clearing existing data...")
	database.DB.Exec("DELETE FROM roadmap_nodes")
	database.DB.Exec("DELETE FROM roadmaps")
	database.DB.Exec("ALTER SEQUENCE roadmaps_id_seq RESTART WITH 1")
	database.DB.Exec("ALTER SEQUENCE roadmap_nodes_id_seq RESTART WITH 1")
}

func seedRoadmaps() {
	fmt.Println("🗺️  Creating roadmaps with nodes...")

	// Roadmap 1: Разработка программного обеспечения
	roadmap1 := models.Roadmap{
		SpecializationID: 1,
		Title:            "Учебный план: Разработка программного обеспечения",
		Description:      "Комплексная программа подготовки специалистов по разработке современного программного обеспечения",
		Version:          1,
		IsPublished:      true,
	}

	if err := database.DB.Create(&roadmap1).Error; err != nil {
		log.Printf("Failed to create roadmap 1: %v", err)
	} else {
		fmt.Printf("  ✓ Created roadmap: %s\n", roadmap1.Title)
		createNodesForRoadmap1(roadmap1.ID)
	}

	// Roadmap 2: Веб-разработка
	roadmap2 := models.Roadmap{
		SpecializationID: 3,
		Title:            "Учебный план: Веб-разработка",
		Description:      "Программа обучения современным веб-технологиям и фреймворкам",
		Version:          1,
		IsPublished:      true,
	}

	if err := database.DB.Create(&roadmap2).Error; err != nil {
		log.Printf("Failed to create roadmap 2: %v", err)
	} else {
		fmt.Printf("  ✓ Created roadmap: %s\n", roadmap2.Title)
		createNodesForRoadmap2(roadmap2.ID)
	}

	// Roadmap 3: Машинное обучение (draft)
	roadmap3 := models.Roadmap{
		SpecializationID: 9,
		Title:            "Учебный план: Машинное обучение и AI",
		Description:      "Программа подготовки специалистов в области искусственного интеллекта и машинного обучения",
		Version:          1,
		IsPublished:      false,
	}

	if err := database.DB.Create(&roadmap3).Error; err != nil {
		log.Printf("Failed to create roadmap 3: %v", err)
	} else {
		fmt.Printf("  ✓ Created roadmap: %s (draft)\n", roadmap3.Title)
		createNodesForRoadmap3(roadmap3.ID)
	}

	// Roadmap 4: Информационная безопасность
	roadmap4 := models.Roadmap{
		SpecializationID: 11,
		Title:            "Учебный план: Информационная безопасность",
		Description:      "Программа подготовки специалистов по защите информации и кибербезопасности",
		Version:          2,
		IsPublished:      true,
	}

	if err := database.DB.Create(&roadmap4).Error; err != nil {
		log.Printf("Failed to create roadmap 4: %v", err)
	} else {
		fmt.Printf("  ✓ Created roadmap: %s\n", roadmap4.Title)
		createNodesForRoadmap4(roadmap4.ID)
	}
}

func createNodesForRoadmap1(roadmapID uint64) {
	nodes := []map[string]interface{}{
		{
			"id":       "node-1",
			"type":     "start",
			"label":    "Начало обучения",
			"semester": 1,
			"position": map[string]int{"x": 100, "y": 100},
		},
		{
			"id":        "node-2",
			"type":      "subject",
			"label":     "Математический анализ",
			"subjectId": 1,
			"semester":  1,
			"credits":   6,
			"position":  map[string]int{"x": 100, "y": 200},
		},
		{
			"id":        "node-3",
			"type":      "subject",
			"label":     "Программирование на C++",
			"subjectId": 5,
			"semester":  1,
			"credits":   5,
			"position":  map[string]int{"x": 300, "y": 200},
		},
		{
			"id":        "node-4",
			"type":      "subject",
			"label":     "Алгоритмы и структуры данных",
			"subjectId": 8,
			"semester":  2,
			"credits":   6,
			"position":  map[string]int{"x": 200, "y": 300},
		},
		{
			"id":        "node-5",
			"type":      "subject",
			"label":     "ООП",
			"subjectId": 14,
			"semester":  3,
			"credits":   5,
			"position":  map[string]int{"x": 200, "y": 400},
		},
		{
			"id":        "node-6",
			"type":      "subject",
			"label":     "Архитектура ПО",
			"subjectId": 21,
			"semester":  4,
			"credits":   5,
			"position":  map[string]int{"x": 200, "y": 500},
		},
		{
			"id":        "node-7",
			"type":      "milestone",
			"label":     "Защита курсового проекта",
			"semester":  4,
			"position":  map[string]int{"x": 400, "y": 500},
		},
	}

	for i, nodeData := range nodes {
		jsonData, _ := json.Marshal(nodeData)
		node := models.RoadmapNode{
			JSONData:  datatypes.JSON(jsonData),
			RoadmapID: roadmapID,
		}
		if err := database.DB.Create(&node).Error; err != nil {
			log.Printf("Failed to create node: %v", err)
		} else {
			fmt.Printf("    ✓ Created node %d for roadmap %d\n", i+1, roadmapID)
		}
	}
}

func createNodesForRoadmap2(roadmapID uint64) {
	nodes := []map[string]interface{}{
		{
			"id":       "node-1",
			"type":     "start",
			"label":    "Начало обучения",
			"semester": 1,
			"position": map[string]int{"x": 100, "y": 100},
		},
		{
			"id":        "node-2",
			"type":      "subject",
			"label":     "Программирование на Python",
			"subjectId": 6,
			"semester":  1,
			"credits":   5,
			"position":  map[string]int{"x": 100, "y": 200},
		},
		{
			"id":        "node-3",
			"type":      "subject",
			"label":     "Веб-технологии",
			"subjectId": 12,
			"semester":  2,
			"credits":   6,
			"position":  map[string]int{"x": 100, "y": 300},
		},
		{
			"id":        "node-4",
			"type":      "subject",
			"label":     "Базы данных",
			"subjectId": 9,
			"semester":  3,
			"credits":   5,
			"position":  map[string]int{"x": 100, "y": 400},
		},
		{
			"id":        "node-5",
			"type":      "subject",
			"label":     "DevOps и CI/CD",
			"subjectId": 24,
			"semester":  4,
			"credits":   4,
			"position":  map[string]int{"x": 100, "y": 500},
		},
		{
			"id":        "node-6",
			"type":      "elective",
			"label":     "Облачные технологии",
			"subjectId": 25,
			"semester":  5,
			"credits":   3,
			"position":  map[string]int{"x": 100, "y": 600},
		},
		{
			"id":       "node-7",
			"type":     "practice",
			"label":    "Производственная практика",
			"semester": 6,
			"credits":  6,
			"position": map[string]int{"x": 300, "y": 600},
		},
	}

	for i, nodeData := range nodes {
		jsonData, _ := json.Marshal(nodeData)
		node := models.RoadmapNode{
			JSONData:  datatypes.JSON(jsonData),
			RoadmapID: roadmapID,
		}
		if err := database.DB.Create(&node).Error; err != nil {
			log.Printf("Failed to create node: %v", err)
		} else {
			fmt.Printf("    ✓ Created node %d for roadmap %d\n", i+1, roadmapID)
		}
	}
}

func createNodesForRoadmap3(roadmapID uint64) {
	nodes := []map[string]interface{}{
		{
			"id":       "node-1",
			"type":     "start",
			"label":    "Начало обучения",
			"semester": 1,
			"position": map[string]int{"x": 100, "y": 100},
		},
		{
			"id":        "node-2",
			"type":      "subject",
			"label":     "Математический анализ",
			"subjectId": 1,
			"semester":  1,
			"credits":   6,
			"position":  map[string]int{"x": 100, "y": 200},
		},
		{
			"id":        "node-3",
			"type":      "subject",
			"label":     "Линейная алгебра",
			"subjectId": 2,
			"semester":  1,
			"credits":   5,
			"position":  map[string]int{"x": 300, "y": 200},
		},
		{
			"id":        "node-4",
			"type":      "subject",
			"label":     "Теория вероятностей",
			"subjectId": 4,
			"semester":  2,
			"credits":   6,
			"position":  map[string]int{"x": 200, "y": 300},
		},
		{
			"id":        "node-5",
			"type":      "subject",
			"label":     "Программирование на Python",
			"subjectId": 6,
			"semester":  2,
			"credits":   5,
			"position":  map[string]int{"x": 400, "y": 300},
		},
		{
			"id":        "node-6",
			"type":      "subject",
			"label":     "Машинное обучение",
			"subjectId": 16,
			"semester":  3,
			"credits":   6,
			"position":  map[string]int{"x": 200, "y": 400},
		},
		{
			"id":        "node-7",
			"type":      "subject",
			"label":     "Глубокое обучение",
			"subjectId": 17,
			"semester":  4,
			"credits":   6,
			"position":  map[string]int{"x": 200, "y": 500},
		},
		{
			"id":        "node-8",
			"type":      "elective",
			"label":     "Анализ больших данных",
			"subjectId": 28,
			"semester":  5,
			"credits":   4,
			"position":  map[string]int{"x": 200, "y": 600},
		},
	}

	for i, nodeData := range nodes {
		jsonData, _ := json.Marshal(nodeData)
		node := models.RoadmapNode{
			JSONData:  datatypes.JSON(jsonData),
			RoadmapID: roadmapID,
		}
		if err := database.DB.Create(&node).Error; err != nil {
			log.Printf("Failed to create node: %v", err)
		} else {
			fmt.Printf("    ✓ Created node %d for roadmap %d\n", i+1, roadmapID)
		}
	}
}

func createNodesForRoadmap4(roadmapID uint64) {
	nodes := []map[string]interface{}{
		{
			"id":       "node-1",
			"type":     "start",
			"label":    "Начало обучения",
			"semester": 1,
			"position": map[string]int{"x": 100, "y": 100},
		},
		{
			"id":        "node-2",
			"type":      "subject",
			"label":     "Программирование на C++",
			"subjectId": 5,
			"semester":  1,
			"credits":   5,
			"position":  map[string]int{"x": 100, "y": 200},
		},
		{
			"id":        "node-3",
			"type":      "subject",
			"label":     "Операционные системы",
			"subjectId": 10,
			"semester":  2,
			"credits":   5,
			"position":  map[string]int{"x": 100, "y": 300},
		},
		{
			"id":        "node-4",
			"type":      "subject",
			"label":     "Компьютерные сети",
			"subjectId": 11,
			"semester":  3,
			"credits":   5,
			"position":  map[string]int{"x": 100, "y": 400},
		},
		{
			"id":        "node-5",
			"type":      "subject",
			"label":     "Информационная безопасность",
			"subjectId": 26,
			"semester":  4,
			"credits":   6,
			"position":  map[string]int{"x": 100, "y": 500},
		},
		{
			"id":        "node-6",
			"type":      "subject",
			"label":     "Криптография",
			"subjectId": 27,
			"semester":  5,
			"credits":   6,
			"position":  map[string]int{"x": 100, "y": 600},
		},
		{
			"id":       "node-7",
			"type":     "project",
			"label":    "Дипломный проект",
			"semester": 8,
			"credits":  12,
			"position": map[string]int{"x": 300, "y": 700},
		},
	}

	for i, nodeData := range nodes {
		jsonData, _ := json.Marshal(nodeData)
		node := models.RoadmapNode{
			JSONData:  datatypes.JSON(jsonData),
			RoadmapID: roadmapID,
		}
		if err := database.DB.Create(&node).Error; err != nil {
			log.Printf("Failed to create node: %v", err)
		} else {
			fmt.Printf("    ✓ Created node %d for roadmap %d\n", i+1, roadmapID)
		}
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
