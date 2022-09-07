package handlers

import (
	"fmt"
	"strconv"
	"teching_platform/api/db"
	internals "teching_platform/internal"
	"teching_platform/models"

	"github.com/gofiber/fiber/v2"
)

func AddNewInstructor(c *fiber.Ctx) error {
	instructor := models.Instructor{}
	err := c.BodyParser(&instructor)
	if err != nil {
		fmt.Println(err)
	}
	sqlStet := "INSERT INTO instructors(first_name, last_name, email, phone, address, password) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id"
	row, err := db.DB.Query(sqlStet, instructor.First_name, instructor.Last_name, instructor.Email, instructor.Phone, instructor.Address, instructor.Password)
	if err != nil {
		fmt.Println(err)
	}
	defer row.Close()
	row.Scan(&instructor)

	token, err := internals.GanerateToken(fmt.Sprint(instructor.Id))
	if err != nil {
		fmt.Println(err)
	}
	var data struct {
		user  models.Instructor
		token string
	}
	data.user = instructor
	data.token = token
	return c.Status(200).JSON(data)
}

func LogInInstructor(c *fiber.Ctx) error {
	email := c.Query("email")
	password := c.Query("password")
	instructor := models.Instructor{}
	rows, err := db.DB.Query("SELECT * FROM instructors WHERE email = $1 Limit 1", email)
	if err != nil {
		fmt.Println(err)
	}
	defer rows.Close()
	for rows.Next() {
		err := rows.Scan(&instructor.Id, &instructor.First_name, &instructor.Last_name, &instructor.Email, &instructor.Phone, &instructor.Address, &instructor.Password)
		if err != nil {
			fmt.Println(err)
		}
	}
	if instructor.Password == password {
		token, err := internals.GanerateToken(fmt.Sprint(instructor.Id))
		if err != nil {
			fmt.Println(err)
		}
		var data struct {
			user  models.Instructor
			token string
		}
		data.user = instructor
		data.token = token
		return c.Status(200).JSON(data)
	}

	return c.Status(400).SendString("email or password is incorrect")
}

func GetInstructorsList(c *fiber.Ctx) error {
	instructors := []models.Instructor{}
	from := c.Query("from")
	limit := c.Query("limit")
	fromInt, err := strconv.Atoi(from)
	if err != nil {
		fromInt = 0
	}
	limitInt, err := strconv.Atoi(limit)
	if err != nil {
		limitInt = 20
	}
	rows, err := db.DB.Query("SELECT * FROM instructors OFFSET $1 FETCH FIRST $2 ROWS ONLY", fromInt, limitInt)
	if err != nil {
		fmt.Println(err)
	}
	defer rows.Close()
	for rows.Next() {
		instructor := models.Instructor{}
		err := rows.Scan(&instructor.Id, &instructor.First_name, &instructor.Last_name, &instructor.Email, &instructor.Phone, &instructor.Address, &instructor.Password)
		if err != nil {
			fmt.Println(err)
		}
		instructors = append(instructors, instructor)
	}
	return c.Status(200).JSON(instructors)
}

func GetSingleInstructor(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	instructor := models.Instructor{}
	if err != nil {
		return c.SendStatus(400)
	}
	row, err := db.DB.Query("SELECT * FROM instructors WHERE id=$1", id)
	if err != nil {
		return c.Status(203).SendString("id not exists")
	}
	defer row.Close()
	row.Scan(&instructor)
	return c.Status(200).JSON(instructor)
}

func UpdateInstructor(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.SendStatus(400)
	}
	instructor := models.Instructor{}
	err = c.BodyParser(&instructor)
	if err != nil {
		return c.SendStatus(400)
	}
	row, err := db.DB.Query("UPDATE instructors SET first_name=$1, last_name=$2, email=$3, phone=$4, address=$5, password=$6 WHERE id=$11 RETURNING id", instructor.First_name, instructor.Last_name, instructor.Email, instructor.Phone, instructor.Address, instructor.Password, id)
	if err != nil {
		return c.SendStatus(400)
	}
	defer row.Close()
	row.Scan(&instructor)
	return c.Status(200).JSON(instructor)
}
