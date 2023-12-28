package internals

import (
	"teching_platform/api/db"
	"teching_platform/models"
)

func MigrateDb() {
	db.GormDB.AutoMigrate(&models.Assigment{})
	db.GormDB.AutoMigrate(&models.Category{})
	db.GormDB.AutoMigrate(&models.Course{})
	db.GormDB.AutoMigrate(&models.Lesson{})
	db.GormDB.AutoMigrate(&models.Material{})
	db.GormDB.AutoMigrate(&models.Message{})
	db.GormDB.AutoMigrate(&models.MindMap{})
	db.GormDB.AutoMigrate(&models.Node{})
	db.GormDB.AutoMigrate(&models.Module{})
	db.GormDB.AutoMigrate(&models.Quiz{})
	db.GormDB.AutoMigrate(&models.QOption{})
}
