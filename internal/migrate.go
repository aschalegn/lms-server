package internals

import (
	"teching_platform/api/db"
	"teching_platform/models"
)

func MigrateDb() {
	db.DB.AutoMigrate(&models.Assigment{})
	db.DB.AutoMigrate(&models.Category{})
	db.DB.AutoMigrate(&models.Course{})
	db.DB.AutoMigrate(&models.Lesson{})
	db.DB.AutoMigrate(&models.Material{})
	db.DB.AutoMigrate(&models.Message{})
	db.DB.AutoMigrate(&models.MindMap{})
	db.DB.AutoMigrate(&models.Node{})
	db.DB.AutoMigrate(&models.Module{})
	db.DB.AutoMigrate(&models.Quiz{})
	db.DB.AutoMigrate(&models.QOption{})
}
