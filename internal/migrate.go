package internals

import (
	"teching_platform/api/db"
	"teching_platform/models"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func MigrateDb() {
	err := db.DB.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)}).AutoMigrate(
		&models.Assigment{},
		&models.Category{},
		&models.Course{},
		&models.Lesson{},
		&models.Material{},
		&models.Message{},
		&models.MindMap{},
		&models.Node{},
		&models.Module{},
		&models.Quiz{},
		&models.QOption{},
		&models.Class{},
		&models.Session{},
		&models.SessionParticipant{},
		&models.SessionAnswer{},
	)
	if err != nil {
		panic(err)
	}
}
