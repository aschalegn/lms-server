package db

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "As132le132"
	dbname   = "lms"
)

var (
	psqlInfo = fmt.Sprintf("host=%s port=%d user=%s "+
		"password=%s dbname=%s sslmode=disable",
		host,
		port,
		user,
		password,
		dbname)
	DB *sql.DB
)

func ConnectToDB() {
	db,
		err := sql.Open("postgres",
		psqlInfo)
	if err != nil {
		fmt.Println("Error connecting to database",
			err)
	} else {
		fmt.Println("db connected")
		DB = db

		DB.Query(`CREATE TABLE IF NOT EXISTS courses (
			id SERIAL PRIMARY KEY, 
			name VARCHAR(255), 
			description VARCHAR(255), 
			image VARCHAR(255), 
			price FLOAT, 
			duration FLOAT)`)

		DB.Query(`CREATE TABLE IF NOT EXISTS teachers (
			id SERIAL PRIMARY KEY, 
			first_name VARCHAR(255), 
			last_name VARCHAR(255), 
			email VARCHAR(255) NOT NULL unique, 
			phone VARCHAR(255), 
			image VARCHAR(255), 
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),updated_at TIMESTAMP NOT NULL DEFAULT NOW())`)

		DB.Query(`CREATE TABLE IF NOT EXISTS students (
			id SERIAL PRIMARY KEY, 
			first_name VARCHAR(255), 
			last_name VARCHAR(255), 
			email VARCHAR(255) NOT NULL unique, 
			phone VARCHAR(255),
			image VARCHAR(255),
			address JSON(255), 
			created_at TIMESTAMP NOT NULL DEFAULT NOW(), 
			updated_at TIMESTAMP NOT NULL DEFAULT NOW())`)

		_, err := DB.Query(`CREATE TABLE IF NOT EXISTS course_teachers (
			course_id INTEGER, 
			teacher_id INTEGER, 
			CONSTRAINT course_courses_pkey FOREIGN KEY (course_id) REFERENCES courses(id) ON DELETE CASCADE, 
			CONSTRAINT course_teachers_pkey FOREIGN KEY (teacher_id) REFERENCES teachers(id) ON DELETE CASCADE)`)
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
			created_at TIMESTAMP NOT NULL DEFAULT NOW(), 
			updated_at TIMESTAMP NOT NULL DEFAULT NOW())`)

		DB.Query(`CREATE TABLE IF NOT EXISTS student_course (
			course_id INTEGER, 
			student_id INTEGER, 
			CONSTRAINT course_courses_pkey FOREIGN KEY (course_id) REFERENCES courses(id) ON DELETE CASCADE, 
			CONSTRAINT course_students_pkey FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE)`)
		_, err = DB.Query(`CREATE TABLE IF NOT EXISTS assigments (
			id SERIAL PRIMARY KEY, 
			name VARCHAR(255), 
			description VARCHAR(255), 
			image VARCHAR(255), 
			duration FLOAT, 
			course INTEGER, 
			created_at TIMESTAMP NOT NULL DEFAULT NOW(), 
			updated_at TIMESTAMP NOT NULL DEFAULT NOW(), 
			isCompleted BOOLEAN, 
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
			media VARCHAR(255),
			duration FLOAT,
			body Text,
			topic VARCHAR(50),
			type VARCHAR(255),
			module INTEGER,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
			CONSTRAINT lessons_module_pkey FOREIGN KEY (module) REFERENCES modules(id) ON DELETE CASCADE
		)`)

		if err != nil {
			panic(err)
		}
	}
}
