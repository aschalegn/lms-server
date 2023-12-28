package handlers

import (
	"fmt"
	"strconv"
	"teching_platform/api/db"
	"teching_platform/models"

	"github.com/gofiber/fiber/v2"
)

func AddNewLesson(c *fiber.Ctx) error {
	lesson := models.Lesson{}
	if err := c.BodyParser(&lesson); err != nil {
		return c.Status(500).SendString(err.Error())
	}
	// fmt.Println(lesson.Material)
	fmt.Println(lesson.Module)
	db.GormDB.Create(&lesson)
	return c.Status(200).JSON(lesson)
}

func GetLessonsList(c *fiber.Ctx) error {
	lessons := []models.Lesson{}
	courseID := c.Query("course_id")
	var from int
	var limit int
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
			limit = 20
		}
		limit = limitInt
	}
	db.GormDB.Offset(from).Limit(limit).Where("course= ?", courseID).Find(&lessons)

	c.Response().Header.Add("Access-Control-Expose-Headers", "Content-Range")
	c.Set("Content-Range", "lessons %d-%d/200")
	return c.Status(200).JSON(lessons)
}

func GetSingleLesson(c *fiber.Ctx) error {
	lesson := models.Lesson{}
	id, _ := strconv.Atoi(c.Params("id"))
	db.GormDB.Model(&lesson).Preload("Material").Where("id= ?", id).First(&lesson)
	return c.Status(200).JSON(lesson)
}

func UpdateLesson(c *fiber.Ctx) error {
	id := c.Params("id")
	lesson := models.Lesson{}
	if err := c.BodyParser(&lesson); err != nil {
		fmt.Println(err)
		return c.Status(400).SendString(err.Error())
	}
	err := db.GormDB.Model(&lesson).Where("id", id).Updates(&lesson).Error
	if err != nil {
		fmt.Println(err)
		return c.Status(400).JSON("")
	}
	return c.Status(200).JSON(lesson)
}
