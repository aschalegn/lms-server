package handlers

import (
	"fmt"
	"strconv"
	"teching_platform/api/db"
	internals "teching_platform/internal"
	"teching_platform/models"

	"github.com/gofiber/fiber/v2"
)

func AddNewTeacher(c *fiber.Ctx) error {
	teacher := models.Teacher{}
	err := c.BodyParser(&teacher)
	if err != nil {
		fmt.Println(err)
	}
	sqlStet := "INSERT INTO teachers(first_name, last_name, email, phone, address, password) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id"
	row, err := db.DB.Query(sqlStet, teacher.First_name, teacher.Last_name, teacher.Email, teacher.Phone, teacher.Address, teacher.Password)
	if err != nil {
		fmt.Println(err)
	}
	defer row.Close()
	row.Scan(&teacher)

	token, err := internals.GanerateToken(fmt.Sprint(teacher.Id))
	if err != nil {
		fmt.Println(err)
	}
	var data struct {
		user  models.Teacher
		token string
	}
	data.user = teacher
	data.token = token
	return c.Status(200).JSON(data)
}

func LogInTeacher(c *fiber.Ctx) error {
	email := c.Query("email")
	password := c.Query("password")
	teacher := models.Teacher{}
	rows, err := db.DB.Query("SELECT * FROM teachers WHERE email = $1 Limit 1", email)
	if err != nil {
		fmt.Println(err)
	}
	defer rows.Close()
	for rows.Next() {
		err := rows.Scan(&teacher.Id, &teacher.First_name, &teacher.Last_name, &teacher.Email, &teacher.Phone, &teacher.Address, &teacher.Password)
		if err != nil {
			fmt.Println(err)
		}
	}
	if teacher.Password == password {
		token, err := internals.GanerateToken(fmt.Sprint(teacher.Id))
		if err != nil {
			fmt.Println(err)
		}
		var data struct {
			user  models.Teacher
			token string
		}
		data.user = teacher
		data.token = token
		return c.Status(200).JSON(data)
	}

	return c.Status(400).SendString("email or password is incorrect")
}

func GetTeachersList(c *fiber.Ctx) error {
	teachers := []models.Teacher{}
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
	rows, err := db.DB.Query("SELECT * FROM teachers OFFSET $1 FETCH FIRST $2 ROWS ONLY", fromInt, limitInt)
	if err != nil {
		fmt.Println(err)
	}
	defer rows.Close()
	for rows.Next() {
		teacher := models.Teacher{}
		err := rows.Scan(&teacher.Id, &teacher.First_name, &teacher.Last_name, &teacher.Email, &teacher.Phone, &teacher.Address, &teacher.Password)
		if err != nil {
			fmt.Println(err)
		}
		teachers = append(teachers, teacher)
	}
	return c.Status(200).JSON(teachers)
}

func GetSingleTeacher(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	teacher := models.Teacher{}
	if err != nil {
		return c.SendStatus(400)
	}
	row, err := db.DB.Query("SELECT * FROM teachers WHERE id=$1", id)
	if err != nil {
		return c.Status(203).SendString("id not exists")
	}
	defer row.Close()
	row.Scan(&teacher)
	return c.Status(200).JSON(teacher)
}

func UpdateTeacher(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.SendStatus(400)
	}
	teacher := models.Teacher{}
	err = c.BodyParser(&teacher)
	if err != nil {
		return c.SendStatus(400)
	}
	row, err := db.DB.Query("UPDATE teachers SET first_name=$1, last_name=$2, email=$3, phone=$4, address=$5, password=$6 WHERE id=$11 RETURNING id", teacher.First_name, teacher.Last_name, teacher.Email, teacher.Phone, teacher.Address, teacher.Password, id)
	if err != nil {
		return c.SendStatus(400)
	}
	defer row.Close()
	row.Scan(&teacher)
	return c.Status(200).JSON(teacher)
}
