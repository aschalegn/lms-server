package handlers

import (
	"fmt"
	"strconv"
	"teching_platform/api/db"
	"teching_platform/models"

	"github.com/gofiber/fiber/v2"
)

func AddNewQuetion(c *fiber.Ctx) error {
	quetion := models.Quetion{}
	err := c.BodyParser(&quetion)
	if err != nil {
		fmt.Printf("Error parsing quetion %v", err)
		return c.Status(400).JSON(fiber.Map{"status": 400, "message": "Error parsing quetion"})
	}
	insertedId := db.GormDB.Create(&quetion)
	db.GormDB.First(&quetion, insertedId).Preload("QOption")
	return c.Status(201).JSON(quetion)
}

func GetAllQuetions(c *fiber.Ctx) error {
	quetions := []models.Quetion{}
	err := db.GormDB.Find(&quetions)
	if err != nil {
		panic(err)
	}
	return c.Status(200).JSON(quetions)
}

func GetQuetion(c *fiber.Ctx) error {
	quetion := models.Quetion{}
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		panic(err)
	}
	db.GormDB.First(&quetion, id)
	return c.Status(200).JSON(quetion)
}

func UpdateQuetion(c *fiber.Ctx) error {
	quetion := models.Quetion{}
	err := c.BodyParser(&quetion)
	if err != nil {
		panic(err)
	}
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		panic(err)
	}
	db.GormDB.Model(&quetion).Where("id=?", id).Updates(&quetion)
	return c.Status(200).JSON(quetion)
}

func DeleteQuetion(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		panic(err)
	}
	db.GormDB.Delete(&models.Quetion{}, id)
	return c.SendStatus(200)
}
