package handlers

import (
	"fmt"
	"strconv"
	"teching_platform/api/db"
	internals "teching_platform/internal"
	"teching_platform/models"

	"github.com/gofiber/fiber/v2"
)

func AddNewStudent(c *fiber.Ctx) error {
	student := models.Student{}
	err := c.BodyParser(&student)
	if err != nil {
		panic(err)
	}
	hash, err := internals.HashPassword(student.Password)
	if err != nil {
		fmt.Println(err)
	}
	student.Password = hash
	query := "INSERT INTO students(first_name, last_name, email, phone,  password) VALUES ($1, $2, $3, $4, $5) RETURNING id"
	newStuden, err := db.DB.Query(query, student.First_name, student.Last_name, student.Email, student.Phone, student.Password)
	if err != nil {
		fmt.Println(err)
	}
	defer newStuden.Close()
	newStuden.Scan(&student)
	token, err := internals.GanerateToken(string(student.Email))
	if err != nil {
		panic(err)
	}
	return c.Status(201).JSON(fiber.Map{"user": student, "token": token})
}

func LogInStudent(c *fiber.Ctx) error {
	email := c.Query("email")
	password := c.Query("password")
	student := models.Student{}
	fmt.Println(email, password)
	rows, err := db.DB.Query("SELECT * FROM students WHERE email = $1", email)
	if err != nil {
		fmt.Println(err)
	}
	defer rows.Close()
	for rows.Next() {
		err := rows.Scan(&student.Id, &student.First_name, &student.Last_name, &student.Email, &student.Phone, &student.Address, &student.Image, &student.Password, &student.Created_at, &student.Updated_at)
		if err != nil {
			fmt.Println(err)
		}
	}
	decrypt, _ := internals.DencryptPassword(student.Password, password)

	if decrypt {
		token, err := internals.GanerateToken(student.Email)
		if err != nil {
			fmt.Println(err)
		}
		return c.Status(200).JSON(fiber.Map{"user": student, "token": token})
	}
	return c.Status(400).SendString("email or password is incorrect")
}

func GetStudentsList(c *fiber.Ctx) error {
	students := []models.Student{}
	var from string
	var limit string
	if c.Query("from") != "" {
		from = c.Query("from")
	} else {
		from = "0"
	}
	if c.Query("limit") != "" {
		limit = c.Query("limit")
	} else {
		limit = "20"
	}
	rows, err := db.DB.Query("SELECT * FROM students LIMIT CAST($1 AS INTEGER) OFFSET CAST($2 AS INTEGER)", limit, from)
	if err != nil {
		fmt.Println(err)
		c.Status(400).SendString("error")
	}
	defer rows.Close()
	for rows.Next() {
		student := models.Student{}
		err := rows.Scan(&student.Id, &student.First_name, &student.Last_name, &student.Email, &student.Phone,
			&student.Image, &student.Created_at, &student.Updated_at, &student.Address, &student.Password)
		if err != nil {
			fmt.Println(err)
		}
		students = append(students, student)
	}
	return c.Status(200).JSON(students)
}

func GetSinglestudent(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	student := models.Student{}
	if err != nil {
		return c.SendStatus(400)
	}
	err = db.DB.QueryRow("SELECT * FROM students WHERE id=$1", id).Scan(&student.Id, &student.First_name, &student.Last_name, &student.Email, &student.Phone,
		&student.Image, &student.Created_at, &student.Updated_at, &student.Address, &student.Password)
	if err != nil {
		return c.Status(203).SendString("id not exists")
	}
	return c.Status(200).JSON(student)
}

func UpdateStudent(c *fiber.Ctx) error {
	return nil
}

func DeleteStudent(c *fiber.Ctx) error {
	return nil
}

func GetStudentCourses(c *fiber.Ctx) error {
	return nil
}

func EnrollToCourse(c *fiber.Ctx) error {
	params := c.Params("id")
	id, err := strconv.Atoi(params)
	if err != nil {
		return c.SendStatus(400)
	}
	course_id := c.Body()
	const query = `INSERT INTO student_courses(student_id, course_id) VALUES ($1, $2)`
	row, err := db.DB.Query(query, id, course_id)
	if err != nil {
		return c.SendStatus(400)
	}
	defer row.Close()
	row.Scan()
	fmt.Println(row)
	return c.SendStatus(200)
	// return nil
}
