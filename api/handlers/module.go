package handlers

import (
	"fmt"
	"strconv"
	"teching_platform/api/db"
	"teching_platform/models"

	"github.com/gofiber/fiber/v2"
)

func AddNewModule(c *fiber.Ctx) error {
	module := models.Module{}

	err := c.BodyParser(&module)
	if err != nil {
		fmt.Println(err)
		return c.Status(500).SendString(err.Error())
	}
	err = db.GormDB.Create(&module).Error
	if err != nil {
		fmt.Println(err)
	}
	return c.Status(200).JSON(module)
}

func GetModulesList(c *fiber.Ctx) error {
	modules := []models.Module{}
	courseID := c.Query("course_id")
	var from int
	limit := 20
	if c.Query("from") != "" {
		fromInt, err := strconv.Atoi(c.Query("from"))
		if err != nil {
			from = 0
		}
		from = fromInt
	}
	if c.Query("limit") != "" {
		limitInt, err := strconv.Atoi(c.Query("limit"))
		if err != nil {
			limit = 0
		}
		limit = limitInt
	}
	db.GormDB.Model(&modules).Preload("Lessons").Where("course= ?", courseID).Offset(from).Limit(limit).Find(&modules)
	return c.Status(200).JSON(modules)

}

func GetSingleModule(c *fiber.Ctx) error {
	module := models.Module{}
	id := c.Params("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		panic(err)
	}
	db.GormDB.Model(&module).Preload("Lessons").Where("id= ?", idInt).First(&module)
	return c.Status(200).JSON(module)
}

func UpdateModule(c *fiber.Ctx) error {
	module := models.Module{}
	id := c.Params("id")

	err := c.BodyParser(&module)
	if err != nil {
		return c.Status(500).SendString(err.Error())
	}
	db.GormDB.Model(&module).Where("id= ?", id).Updates(&module)
	return c.Status(200).JSON(module)
}
