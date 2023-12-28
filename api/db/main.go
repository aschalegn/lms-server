package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"teching_platform/models"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	DB     *sql.DB
	GormDB *gorm.DB
)

func ConnectToDB() {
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

	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s "+
		"password=%s dbname=%s sslmode=disable",
		host,
		portInt,
		user,
		password,
		dbname)
	// "postgres://aschalegn:yqznGDSN7s2r@ep-rough-dream-21603353.il-central-1.aws.neon.tech/neondb"
	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		fmt.Println("Error connecting to database",
			err)
		panic(err)
	} else {
		fmt.Println("db connected")
		DB = db
		_, err = DB.Query(`CREATE TABLE IF NOT EXISTS categories (
			id SERIAL PRIMARY KEY,
			title VARCHAR(30),
			description VARCHAR(255),
			tumbnail VARCHAR(30),
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW()
			)`)

		if err != nil {
			panic(err)
		}

		DB.Query(`CREATE TABLE IF NOT EXISTS courses (
			id SERIAL PRIMARY KEY, 
			name VARCHAR(255), 
			category INTEGER,
			description VARCHAR(255),
			summary VARCHAR(255),
			image VARCHAR(255),
			difficulty INTEGER,
			price FLOAT, 
			duration FLOAT,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW(),updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
			CONSTRAINT course_Catogory_pkey FOREIGN KEY (category) REFERENCES categories(id) ON DELETE CASCADE
			)`)

		_, err = DB.Query(`CREATE TABLE IF NOT EXISTS instructors (
			id SERIAL PRIMARY KEY, 
			first_name VARCHAR(255), 
			last_name VARCHAR(255), 
			email VARCHAR(255) NOT NULL unique,
			password VARCHAR(300),
			address JSON,
			phone VARCHAR(255), 
			image VARCHAR(255),
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW()
			)`)
		if err != nil {
			panic(err)
		}
		DB.Query(`CREATE TABLE IF NOT EXISTS students (
			id SERIAL PRIMARY KEY, 
			first_name VARCHAR(255), 
			last_name VARCHAR(255), 
			email VARCHAR(255) NOT NULL unique,
			password VARCHAR(300),
			phone VARCHAR(255),
			image VARCHAR(255),
			address JSON, 
			created_at TIMESTAMP NOT NULL DEFAULT NOW(), 
			updated_at TIMESTAMP NOT NULL DEFAULT NOW())`)

		_, err := DB.Query(`CREATE TABLE IF NOT EXISTS course_instructors (
			course_id INTEGER,
			instructor_id INTEGER,
			CONSTRAINT course_courses_pkey FOREIGN KEY (course_id) REFERENCES courses(id) ON DELETE CASCADE,
			CONSTRAINT course_instructors_pkey FOREIGN KEY (instructor_id) REFERENCES instructors(id) ON DELETE CASCADE)`)
		if err != nil {
			panic(err)
		}

		DB.Query(`CREATE TABLE IF NOT EXISTS modules (
			id SERIAL PRIMARY KEY, 
			course INTEGER REFERENCES courses(id),
			name VARCHAR(255), 
			description VARCHAR(255), 
			image VARCHAR(255), 
			duration FLOAT,
			difficulty INTEGER,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(), 
			updated_at TIMESTAMP NOT NULL DEFAULT NOW())`)

		DB.Query(`CREATE TABLE IF NOT EXISTS student_course (
			course_id INTEGER, 
			student_id INTEGER, 
			CONSTRAINT course_courses_pkey FOREIGN KEY (course_id) REFERENCES courses(id) ON DELETE CASCADE, 
			CONSTRAINT course_students_pkey FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE)`)

		_, err = DB.Query(`CREATE TABLE IF NOT EXISTS assigments (
			id SERIAL PRIMARY KEY, 
			title VARCHAR(255), 
			description VARCHAR(255), 
			image VARCHAR(255), 
			duration FLOAT, 
			course INTEGER, 
			created_at TIMESTAMP NOT NULL DEFAULT NOW(), 
			updated_at TIMESTAMP NOT NULL DEFAULT NOW(), 
			isCompleted BOOLEAN DEFAULT false, 
			CONSTRAINT assigments_course_pkey FOREIGN KEY (course) REFERENCES courses(id) ON DELETE CASCADE)`)
		if err != nil {
			fmt.Println(`assigment table error`,
				err)
			panic(err)
		}

		_, err = DB.Query(`CREATE TABLE IF NOT EXISTS assigments_student (
			id SERIAL PRIMARY KEY, 
			assigment INTEGER, 
			student INTEGER, 
			answer VARCHAR(500), 
			isCompleted BOOLEAN DEFAULT false, 
			isChecked BOOLEAN DEFAULT false, 
			CONSTRAINT student_answer_pkey FOREIGN KEY (assigment) REFERENCES assigments(id) ON DELETE CASCADE, 
			CONSTRAINT student_assigments FOREIGN KEY (student) REFERENCES students(id) ON DELETE CASCADE)`)
		if err != nil {
			panic(err)
		}

		_, err = DB.Query(`CREATE TABLE IF NOT EXISTS lessons (
			id SERIAL PRIMARY KEY,
			title VARCHAR(255),
			description VARCHAR(255),
			material JSON,
			image VARCHAR(255),
			duration FLOAT,
			body Text,
			topic VARCHAR(50),
			type VARCHAR(50),
			module INTEGER,
			isCompleted BOOLEAN DEFAULT false,
			isVisited BOOLEAN DEFAULT false,
			startedAt TIMESTAMP NOT NULL DEFAULT NOW(),
			CONSTRAINT lessons_module_pkey FOREIGN KEY (module) REFERENCES modules(id) ON DELETE CASCADE,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`)

		if err != nil {
			panic(err)
		}

		_, err = DB.Query(`CREATE TABLE IF NOT EXISTS messages (
			id SERIAL PRIMARY KEY,
			student INTEGER,
			body VARCHAR(255),
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
			CONSTRAINT student_massege FOREIGN KEY (student) REFERENCES students(id) ON DELETE CASCADE
		)`)

		if err != nil {
			panic(err)
		}

		// category course relationship
		_, err = DB.Query(`CREATE TABLE IF NOT EXISTS category_course (
			id SERIAL PRIMARY KEY,
			category_id INTEGER,
			course_id INTEGER,
			CONSTRAINT course_category FOREIGN KEY (course_id) REFERENCES courses(id) ON DELETE CASCADE,
			CONSTRAINT category_course FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW()
			)`)

		_, err = DB.Query(`CREATE TABLE IF NOT EXISTS student_courses (
				id SERIAL PRIMARY KEY,
				created_at TIMESTAMP NOT NULL DEFAULT NOW(),
				updated_at TIMESTAMP NOT NULL DEFAULT NOW()
				)`)

		if err != nil {
			panic(err)
		}

		// Category module relationship
		_, err = DB.Query(`CREATE TABLE IF NOT EXISTS category_module (
			id SERIAL PRIMARY KEY,
			category_id INTEGER,
			module_id INTEGER,
			CONSTRAINT module_category FOREIGN KEY (module_id) REFERENCES modules(id) ON DELETE CASCADE,
			CONSTRAINT category_module FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW()
			)`)

		if err != nil {
			panic(err)
		}
	}
}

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

	dbURL := fmt.Sprintf("host=%s port=%d user=%s "+
		"password=%s dbname=%s sslmode=disable",
		host,
		portInt,
		user,
		password,
		dbname)
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		log.Fatalln(err)
	}

	db.AutoMigrate(
		models.Instructor{},
		models.Student{},
		&models.Material{},
		models.Category{},
		models.Lesson{},
		models.Module{},
		models.Assigment{},
		&models.Quiz{},
		&models.Quetion{},
		models.Course{},
		models.QOption{},
		&models.StudentCourse{},
		&models.Class{},
		&models.ClassCourse{},
		&models.ClassStudent{},
		&models.ClassQuiz{},
	)
	GormDB = db
	// ConnectToDB()
	return db
}
