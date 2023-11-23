package handlers

import (
	"fmt"
	"strconv"
	"teching_platform/api/db"
	"teching_platform/models"

	"github.com/gofiber/fiber/v2"
)

func AddNewQuiz(c *fiber.Ctx) error {
	quiz := models.Quiz{}
	err := c.BodyParser(&quiz)
	if err != nil {
		fmt.Printf("Error parsing quiz %v", err)
		return c.Status(400).JSON(fiber.Map{"status": 400, "message": "Error parsing quiz"})
	}
	insertedId := db.GormDB.Create(&quiz)
	db.GormDB.First(&quiz, insertedId)
	println(insertedId)
	return c.Status(201).JSON(quiz)
}

func GetAllQuizs(c *fiber.Ctx) error {
	quizs := []models.Quiz{}
	err := db.GormDB.Model(&models.Quiz{}).Find(&quizs).Preload("Quetions").Error
	if err != nil {
		panic(err)
	}
	return c.Status(200).JSON(quizs)
}

func GetQuiz(c *fiber.Ctx) error {
	quiz := []models.Quiz{}
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		panic(err)
	}
	db.GormDB.Model(&models.Quiz{}).Preload("Quetions").Preload("Quetions.Options").Find(&quiz, id)
	return c.Status(200).JSON(quiz[0])
}

func UpdateQuiz(c *fiber.Ctx) error {
	quiz := models.Quiz{}
	err := c.BodyParser(&quiz)
	if err != nil {
		panic(err)
	}
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		panic(err)
	}
	db.GormDB.Model(&quiz).Where("id= ?", id).Updates(&quiz)
	return c.Status(200).JSON(quiz)
}

func DeleteQuiz(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		panic(err)
	}
	db.GormDB.Delete(&models.Quiz{}, id)
	return c.SendStatus(200)
}
