package database

import (
	"log"

	"backend/config"
	"backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB(cfg *config.Config) (*gorm.DB, error) {
	dsn := cfg.GetDSN()
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	log.Println("Connected to PostgreSQL successfully.")
	DB = db
	return db, nil
}

func RunMigrations(db *gorm.DB) error {
	log.Println("Running GORM Auto-Migrations...")
	err := db.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Component{},
		&models.SavedBuild{},
		&models.BuildComponent{},
		&models.Scenario{},
		&models.CareerProgress{},
	)
	if err != nil {
		return err
	}
	log.Println("Auto-Migrations completed successfully.")
	return nil
}
