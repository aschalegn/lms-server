package handlers

import (
	"fmt"
	"strconv"
	"teching_platform/api/db"
	"teching_platform/models"

	"github.com/gofiber/fiber/v2"
)

func Add_new_course(c *fiber.Ctx) error {
	course := models.Course{}
	// file, err := c.FormFile("image")
	// if condition := err != nil; condition {
	// 	fmt.Println(err)
	// 	return c.Status(500).JSON(err)
	// }
	err := c.BodyParser(&course)
	if err != nil {
		return c.Status(500).SendString(err.Error())
	}
	newCourse, err := db.DB.Query("INSERT INTO courses (name, description, image, price, duration, difficulty) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		course.Name, course.Description, course.Image, course.Price, course.Duration, &course.Defficulty)
	if err != nil {
		fmt.Println(err)
	}
	defer newCourse.Close()
	newCourse.Scan(&course)
	return c.Status(200).JSON(course)
}

func GetCoursesList(c *fiber.Ctx) error {
	courses := []models.Course{}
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
	rows, err := db.DB.Query("SELECT * FROM courses OFFSET CAST($1 AS INTEGER) FETCH FIRST CAST($2 AS INTEGEr) ROWS ONLY", from, limit)
	if err != nil {
		fmt.Println(err)
	}
	defer rows.Close()
	for rows.Next() {
		course := models.Course{}
		err := rows.Scan(&course.Id, &course.Name, &course.Description, &course.Image, &course.Price, &course.Duration, &course.Defficulty, &course.Category.Id)

		if err != nil {
			fmt.Println(err)
		}
		courses = append(courses, course)
	}
	c.Response().Header.Add("Access-Control-Expose-Headers", "Content-Range")
	// contentRange := fmt.Sprintf("courses %d-%d/200", from, limit)
	c.Set("Content-Range", "courses %d-%d/200")
	return c.Status(200).JSON(courses)

}

func GetSingleCourse(c *fiber.Ctx) error {
	id := c.Params("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		c.Status(400)
	}
	course := models.Course{}
	row, err := db.DB.Query("SELECT * FROM courses WHERE id=$1", idInt)
	if err != nil {
		c.Status(400)
	}
	defer row.Close()
	row.Next()
	row.Scan(&course.Id, &course.Name, &course.Description, &course.Image, &course.Price, &course.Duration, &course.Defficulty, &course.Category.Id)
	return c.Status(200).JSON(course)
}

func UpdateCourse(c *fiber.Ctx) error {
	id := c.Params("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		c.Status(400)
	}
	course := models.Course{}
	err = c.BodyParser(&course)
	if err != nil {
		return c.Status(500).SendString(err.Error())
	}
	_, err = db.DB.Query("UPDATE courses SET name=$1, description=$2, image=$3, price=$4, duration=$5, difficulty=$6, category=$7 WHERE id=$8",
		&course.Name, &course.Description, &course.Image, &course.Price, &course.Duration, &course.Defficulty, &course.Category.Id,
		idInt)
	if err != nil {
		fmt.Println(err)
	}
	return c.Status(200).JSON(course)
}

func GETFullCourse(c *fiber.Ctx) error {
	type FullCourse struct {
		Course  models.Course   `json:"course"`
		Modules []models.Module `json:"modules"`
		Lessons []models.Lesson `json:"lessons"`
	}
	fullCourse := FullCourse{}
	module := models.Module{}
	lesson := models.Lesson{}
	course := models.Course{}

	id := c.Params("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		c.Status(400)
	}
	courseRows, err := db.DB.Query(`
	SELECT * FROM courses
	WHERE courses.id = $1`, idInt)
	if err != nil {
		c.Status(400)
	}
	defer courseRows.Close()
	for courseRows.Next() {
		err = courseRows.Scan(
			&course.Id,
			&course.Name,
			&course.Description,
			&course.Image, &course.Price,
			&course.Duration,
			&course.Defficulty,
			&course.Category.Id,
		)
		if err != nil {
			fmt.Println(err)
		}
	}
	fullCourse.Course = course
	modulesRows, err := db.DB.Query(`
	SELECT *
	FROM modules
	WHERE 
		course = $1`, idInt)
	if err != nil {
		panic(err)
	}

	defer modulesRows.Close()
	for modulesRows.Next() {
		err = modulesRows.Scan(&module.Id, &module.Course.Id, &module.Name, &module.Description,
			&module.Image, &module.Duration, &module.Created_at, &module.Updated_at, &module.Difficulty)
		if err != nil {
			panic(err)
		}
		fullCourse.Modules = append(fullCourse.Modules, module)
		lessonsRows, err := db.DB.Query(`
		SELECT * FROM lessons
		WHERE module= $1`, module.Id)
		if err != nil {
			panic(err)
		}
		defer lessonsRows.Close()
		for lessonsRows.Next() {
			err = lessonsRows.Scan(&lesson.Id, &lesson.Title, &lesson.Duration, &lesson.Description, &lesson.Module, &lesson.Created_at, &lesson.Updated_at)
			if err != nil {
				fmt.Println(err)
			}
			module.Lessons = append(fullCourse.Lessons, lesson)
		}
	}
	return c.Status(200).JSON(fullCourse)
}
