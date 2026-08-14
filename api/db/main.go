package db

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	DB *gorm.DB
)

func Init() *gorm.DB {
	godotenv.Load()
	host := os.Getenv("POSTGRES_HOST")
	port := os.Getenv("POSTGRES_PORT")
	user := os.Getenv("POSTGRES_USER")
	password := os.Getenv("POSTGRES_PASSWORD")
	dbname := os.Getenv("POSTGRES_DB")

	portInt, err := strconv.Atoi(port)

	if err != nil {
		panic(err)
	}

	dbURL := fmt.Sprintf("postgresql://%s:%s@%s:%d/%s?sslmode=verify-full",
		user,
		password,
		host,
		portInt,
		dbname)
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{
		Logger: logger.New(log.New(os.Stdout, "", log.LstdFlags), logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		}),
	})
	if err != nil {
		log.Fatalln(err)
	}

	// db.AutoMigrate(
	// 	&models.Instructor{},
	// 	&models.Student{},
	// 	&models.Material{},
	// 	&models.Category{},
	// 	&models.Lesson{},
	// 	&models.Module{},
	// 	&models.Assigment{},
	// 	&models.Quiz{},
	// 	&models.Quetion{},
	// 	&models.Course{},
	// 	&models.QOption{},
	// 	&models.StudentCourse{},
	// 	&models.Class{},
	// 	&models.ClassCourse{},
	// 	&models.ClassStudent{},
	// 	&models.ClassQuiz{},
	// )
	DB = db
	return db
}
