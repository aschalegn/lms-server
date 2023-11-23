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
	fmt.Println(student)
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
		return c.Status(400).JSON("not found")
	}
	// fmt.Println()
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
	classes := []models.ClassStudent{}
	courses := []models.StudentCourse{}
	if err != nil {
		return c.SendStatus(400)
	}
	err = db.GormDB.Model(&student).Where("id", id).First(&student).Error
	err = db.GormDB.Model(&classes).Where("student_id", id).First(&classes).Error
	err = db.GormDB.Model(&courses).Where("student_id", id).First(&courses).Error
	if err != nil {
		fmt.Println(err)
		return c.Status(203).SendString("id not exists")
	}
	return c.Status(200).JSON(fiber.Map{"student": student, "classes": classes})
}

func UpdateStudent(c *fiber.Ctx) error {
	return nil
}

func DeleteStudent(c *fiber.Ctx) error {
	return nil
}
