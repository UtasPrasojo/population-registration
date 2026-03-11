package database

import (
	"fmt"
	"log"
	"os" // Package bawaan untuk ambil env
	"population-registration-be/internal/models"

	"github.com/joho/godotenv" // Library untuk load .env
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	// 1. Load file .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Pastikan key ini sama persis dengan .env
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS") // Sebelumnya kamu pakai DB_PASSWORD
	name := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, pass, name, port,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	fmt.Println("Database connection successful")
	DB = db
}

func MigrateDB() {
	err := DB.AutoMigrate(
		&models.District{},
		&models.Subdistrict{},
		&models.Gender{},
		&models.Relation{},
		&models.Vulnerability{},
		&models.SpecialNeeds{},
		&models.Admin{},

		&models.Reporter{},
		&models.Reported{},

		&models.Reporting{},
		&models.Vulnerable{},
		&models.SpecialReporter{},
	)

	if err != nil {
		log.Fatal("Migration failed:", err)
	}
	fmt.Println("Database migration completed")
}
