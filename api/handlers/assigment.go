package handlers

import (
	"encoding/json"
	"fmt"
	"strconv"
	"teching_platform/api/db"
	"teching_platform/models"

	"github.com/gofiber/fiber/v2"
)

func AddNewAssigment(c *fiber.Ctx) error {
	assigment := models.Assigment{}
	if err := c.BodyParser(&assigment); err != nil {
		return c.Status(500).SendString(err.Error())
	}
	// jsonImage, err := json.Marshal(&assigment.Image)
	// if err != nil {
	// 	panic(err)
	// }
	// if err = db.DB.QueryRow("INSERT INTO assigments (name, description,image,, duration, answer) VALUES ($1, $2, $3, $4, $5) RETURNING id",
	// 	assigment.Name, assigment.Description, jsonImage, assigment.Duration, &assigment.Answer).Scan(&assigment.ID); err != nil {
	// 	fmt.Println(err)
	// }
	if err := db.GormDB.Model(&assigment).Create(assigment).Error; err != nil {
		fmt.Println(err)
		return c.SendStatus(400)
	}
	return c.Status(200).JSON(assigment)
}

func GetAssigmentsList(c *fiber.Ctx) error {
	assigments := []models.Assigment{}
	courseID := c.Query("course_id")
	var from int
	var limit int
	if c.Query("from") != "" {
		i, _ := strconv.Atoi(c.Query("from"))
		from = i
	} else {
		from = 0
	}
	if c.Query("limit") != "" {
		i, _ := strconv.Atoi(c.Query("from"))
		limit = i
	} else {
		limit = 20
	}
	// rows, err := db.DB.Query("SELECT * FROM assigments WHERE course_id=$1 ORDER BY id DESC OFFSET $2 LIMIT $3", courseID, from, limit)
	// if courseID == "" {
	// 	rows, err = db.DB.Query("SELECT * FROM assigments OFFSET CAST($1 AS INTEGER) FETCH FIRST CAST($2 AS INTEGEr) ROWS ONLY", from, limit)
	// }
	err := db.GormDB.Model(&assigments).Where("courseId=?", courseID).Offset(from).Limit(limit)
	if err != nil {
		fmt.Println(err)
	}
	// defer rows.Close()
	// for rows.Next() {
	// 	assigment := models.Assigment{}
	// 	err := rows.Scan(&assigment.ID, &assigment.Name, &assigment.Description, &assigment.Duration, &assigment.IsCompleted, &assigment.Answer)
	// 	if err != nil {
	// 		fmt.Println(err)
	// 	}
	// 	assigments = append(assigments, assigment)
	// }
	c.Response().Header.Add("Access-Control-Expose-Headers", "Content-Range")
	// c.Set("Content-Range", "assigments %d-%d/200")
	return c.Status(200).JSON(assigments)

}

func GetSingleAssigment(c *fiber.Ctx) error {
	id := c.Params("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		c.Status(400)
	}
	assigment := models.Assigment{}
	err = db.DB.QueryRow("SELECT * FROM assigments WHERE id=$1", idInt).Scan(&assigment.ID, &assigment.Name, &assigment.Description, &assigment.Duration,
		&assigment.Created_at, &assigment.Updated_at, &assigment.IsCompleted)
	if err != nil {
		c.Status(400)
	}
	return c.Status(200).JSON(assigment)
}

func UpdateAssigment(c *fiber.Ctx) error {
	id := c.Params("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		c.Status(400)
	}
	assigment := models.Assigment{}
	if err = c.BodyParser(&assigment); err != nil {
		return c.Status(500).SendString(err.Error())
	}
	jsonImage, err := json.Marshal(&assigment.Image)
	if err != nil {
		panic(err)
	}
	_, err = db.DB.Query("UPDATE assigments SET title=$1, description=$2, image=$3, course=$4, duration=$5, material=$6 WHERE id=$7",
		&assigment.Name, &assigment.Description, &assigment.Image, &assigment.Course, &assigment.Duration, jsonImage, idInt)
	if err != nil {
		panic(err)
	}
	return c.Status(200).JSON(assigment)
}
