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

	newModule, err := db.DB.Query("INSERT INTO modules (course, name, description, image, duration) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		&module.Course.Id, module.Name, module.Description, module.Image, module.Duration)
	if err != nil {
		fmt.Println(err)
	}
	defer newModule.Close()
	newModule.Scan(&module)
	return c.Status(200).JSON(module)
}

func GetModulesList(c *fiber.Ctx) error {
	modules := []models.Module{}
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
	rows, err := db.DB.Query("SELECT * FROM modules WHERE course_id=$1 ORDER BY id DESC OFFSET $2 LIMIT $3", courseID, from, limit)
	if courseID == "" {
		rows, err = db.DB.Query("SELECT * FROM modules OFFSET CAST($1 AS INTEGER) FETCH FIRST CAST($2 AS INTEGEr) ROWS ONLY", from, limit)
	}
	if err != nil {
		fmt.Println(err)
	}
	defer rows.Close()
	for rows.Next() {
		module := models.Module{}
		err := rows.Scan(&module.Id, &module.Course.Id, &module.Name, &module.Description,
			&module.Image, &module.Duration, &module.Created_at, &module.Updated_at, &module.Difficulty)
		if err != nil {
			fmt.Println(err)
		}
		modules = append(modules, module)
	}
	c.Response().Header.Add("Access-Control-Expose-Headers", "Content-Range")
	c.Set("Content-Range", "modules %d-%d/200")
	return c.Status(200).JSON(modules)

}

func GetSingleModule(c *fiber.Ctx) error {
	id := c.Params("id")
	idInt, err := strconv.Atoi(id)
	lessons := []models.Lesson{}
	if err != nil {
		c.Status(400)
	}
	module := models.Module{}
	row, err := db.DB.Query("SELECT * FROM modules WHERE id=$1", idInt)
	if err != nil {
		c.Status(400)
	}
	defer row.Close()
	for row.Next() {
		err = row.Scan(&module.Id, &module.Course.Id, &module.Name, &module.Description, &module.Image, &module.Duration,
			&module.Created_at, &module.Updated_at, &module.Difficulty)
		if err != nil {
			panic(err)
		}
	}
	lesson := models.Lesson{}

	lessonsRow, err := db.DB.Query("SELECT id, title, image, description, duration FROM lessons WHERE module=$1", idInt)
	if err != nil {
		panic(err)
	}
	defer lessonsRow.Close()
	for lessonsRow.Next() {
		err = lessonsRow.Scan(&lesson.Id, &lesson.Title, &lesson.Image, &lesson.Description, &lesson.Duration)
		// &lesson.Body, &lesson.Topic, &lesson.LessonType, &lesson.Module.Id, &lesson.Created_at, &lesson.Updated_at, &lesson.Media, &lesson.Module
		if err != nil {
			panic(err)
		}
		lessons = append(lessons, lesson)
	}
	module.Lessons = lessons
	return c.Status(200).JSON(module)
}

func UpdateModule(c *fiber.Ctx) error {
	id := c.Params("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		c.Status(400)
	}
	module := models.Module{}
	err = c.BodyParser(&module)
	if err != nil {
		return c.Status(500).SendString(err.Error())
	}
	_, err = db.DB.Query("UPDATE modules SET course=$1, name=$2, description=$3, image=$4, duration=$5, created_at=$6, updated_at=$7, difficulty=$8 WHERE id=$9",
		&module.Course.Id, &module.Name, &module.Description, &module.Image, &module.Duration,
		&module.Created_at, &module.Updated_at, &module.Difficulty,
		idInt)
	if err != nil {
		fmt.Println(err)
	}
	return c.Status(200).JSON(module)
}
