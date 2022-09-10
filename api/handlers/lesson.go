package handlers

import (
	"encoding/json"
	"fmt"
	"log"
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
	jsonObj, err := json.Marshal(lesson.Media)
	if err != nil {
		// panic()
		log.Println(err)
	}
	if err = db.DB.QueryRow("INSERT INTO lessons (title, description, duration, module, media) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		lesson.Title, lesson.Description, lesson.Duration, &lesson.Module.Id, jsonObj).Scan(&lesson.Id); err != nil {
		fmt.Println(err)
	}
	// newLesson.Scan(&lesson)
	return c.Status(200).SendString(",sdnckjbdk")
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
	err = db.DB.QueryRow("SELECT * FROM lessons WHERE id=$1", idInt).Scan(&lesson.Id, &lesson.Title, &lesson.Description, &lesson.Media, &lesson.Image, &lesson.Duration,
		&lesson.Body, &lesson.Topic, &lesson.LessonType, &lesson.Module.Id, &lesson.Created_at, &lesson.Updated_at)
	if err != nil {
		c.Status(400)
	}
	return c.Status(200).JSON(lesson)
}

func UpdateLesson(c *fiber.Ctx) error {
	id := c.Params("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		c.Status(400)
	}
	lesson := models.Lesson{}
	if err = c.BodyParser(&lesson); err != nil {
		return c.Status(500).SendString(err.Error())
	}
	jsonMedia, err := json.Marshal(&lesson.Media)
	if err != nil {
		panic(err)
	}
	_, err = db.DB.Query("UPDATE lessons SET title=$1, description=$2, image=$3, module=$4, duration=$5, media=$6 WHERE id=$7",
		&lesson.Title, &lesson.Description, &lesson.Image, &lesson.Module.Id, &lesson.Duration, jsonMedia, idInt)
	if err != nil {
		panic(err)
	}
	return c.Status(200).JSON(lesson)
}
