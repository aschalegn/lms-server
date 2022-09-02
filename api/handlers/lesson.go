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

	newLesson, err := db.DB.Query("INSERT INTO lessons (course,name, description,  duration) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		&lesson.Module.Id, lesson.Title, lesson.Description, lesson.Duration)
	if err != nil {
		fmt.Println(err)
	}
	defer newLesson.Close()
	newLesson.Scan(&lesson)
	return c.Status(200).JSON(lesson)
}

func GetLessonsList(c *fiber.Ctx) error {
	lessons := []models.Lesson{}
	courseID := c.Query("course_id")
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
	rows, err := db.DB.Query("SELECT * FROM lessons WHERE course_id=$1 ORDER BY id DESC OFFSET $2 LIMIT $3", courseID, from, limit)
	if courseID == "" {
		rows, err = db.DB.Query("SELECT * FROM lessons OFFSET CAST($1 AS INTEGER) FETCH FIRST CAST($2 AS INTEGEr) ROWS ONLY", from, limit)
	}
	if err != nil {
		fmt.Println(err)
	}
	defer rows.Close()
	for rows.Next() {
		lesson := models.Lesson{}
		err := rows.Scan(&lesson.Id, &lesson.Title, &lesson.Description, &lesson.Media, &lesson.Module.Id, &lesson.Duration)
		if err != nil {
			fmt.Println(err)
		}
		lessons = append(lessons, lesson)
	}
	c.Response().Header.Add("Access-Control-Expose-Headers", "Content-Range")
	c.Set("Content-Range", "lessons %d-%d/200")
	return c.Status(200).JSON(lessons)

}

func GetSingleLesson(c *fiber.Ctx) error {
	id := c.Params("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		c.Status(400)
	}
	lesson := models.Lesson{}
	row, err := db.DB.Query("SELECT * FROM lessons WHERE id=$1", idInt)
	if err != nil {
		c.Status(400)
	}
	defer row.Close()
	row.Next()
	row.Scan(&lesson.Id, &lesson.Title, &lesson.Description, &lesson.Media, &lesson.Module.Id, &lesson.Duration)
	return c.Status(200).JSON(lesson)
}

func UpdateLesson(c *fiber.Ctx) error {
	id := c.Params("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		c.Status(400)
	}
	lesson := models.Lesson{}
	err = c.BodyParser(&lesson)
	if err != nil {
		return c.Status(500).SendString(err.Error())
	}
	_, err = db.DB.Query("UPDATE lessons SET name=$1, description=$2, image=$3, price=$4, duration=$5 WHERE id=$6", lesson.Title, lesson.Description, lesson.Media, lesson.Module.Id, lesson.Duration, idInt)
	if err != nil {
		fmt.Println(err)
	}
	return c.Status(200).JSON(lesson)
}
