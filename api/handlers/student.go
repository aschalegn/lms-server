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
	err = db.GormDB.Model(student).Create(&student).Error
	if err != nil {
		fmt.Println(err)
	}
	token, err := internals.GanerateToken(student.Email)
	if err != nil {
		panic(err)
	}
	return c.Status(201).JSON(fiber.Map{"user": student, "token": token})
}

func LogInStudent(c *fiber.Ctx) error {
	email := c.Query("email")
	password := c.Query("password")
	student := models.Student{}
	err := db.GormDB.Model(student).Where("email=?", email).First(&student).Error
	if err != nil {
		fmt.Println(err)
	}
	decrypt, _ := internals.DencryptPassword(student.Password, password)

	if decrypt {
		token, err := internals.GanerateToken(student.Email)
		if err != nil {
			fmt.Println(err)
		}
		return c.Status(200).JSON(fiber.Map{"user": student, "token": token, "role": "student"})
	}
	return c.Status(400).SendString("email or password is incorrect")
}

func GetStudentsList(c *fiber.Ctx) error {
	students := []models.Student{}
	var from int
	var limit int
	if c.Query("from") != "" {
		from, _ = strconv.Atoi(c.Query("from"))
	} else {
		from = 0
	}
	if c.Query("limit") != "" {
		limit, _ = strconv.Atoi(c.Query("limit"))
	} else {
		limit = 20
	}
	err := db.GormDB.Model(students).Offset(from * limit).Limit(limit).Find(&students).Error
	if err != nil {
		fmt.Println(err)
		c.Status(400).SendString("error")
	}
	return c.Status(200).JSON(students)
}

func GetSinglestudent(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	student := models.Student{}
	if err != nil {
		return c.SendStatus(400)
	}
	err = db.GormDB.Model(student).Where("id", id).First(&student).Error
	// err = db.DB.QueryRow("SELECT * FROM students WHERE id=$1", id).Scan(&student.Id, &student.First_name, &student.Last_name, &student.Email, &student.Phone,
	// 	&student.Image, &student.Created_at, &student.Updated_at, &student.Address, &student.Password)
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
