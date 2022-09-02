package handlers

import (
	"fmt"
	"log"
	"strconv"
	"teching_platform/api/db"
	"teching_platform/models"

	"github.com/gofiber/fiber/v2"
)

func AddNewModule(c *fiber.Ctx) error {
	module := models.Module{}

	if err := c.BodyParser(&module); err != nil {
		return c.Status(500).SendString(err.Error())
	}

	log.Println(module.Description)
	newModule, err := db.DB.Query("INSERT INTO modules (course,name, description, image, duration) VALUES ($1, $2, $3, $4, $5) RETURNING id",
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
		err := rows.Scan(&module.Id, &module.Name, &module.Description, &module.Image, &module.Lessons, &module.Duration)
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
	if err != nil {
		c.Status(400)
	}
	module := models.Module{}
	row, err := db.DB.Query("SELECT * FROM modules WHERE id=$1", idInt)
	if err != nil {
		c.Status(400)
	}
	defer row.Close()
	row.Next()
	row.Scan(&module.Id, &module.Name, &module.Description, &module.Image, &module.Lessons, &module.Duration)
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
	_, err = db.DB.Query("UPDATE modules SET name=$1, description=$2, image=$3, price=$4, duration=$5 WHERE id=$6", module.Name, module.Description, module.Image, module.Lessons, module.Duration, idInt)
	if err != nil {
		fmt.Println(err)
	}
	return c.Status(200).JSON(module)
}
