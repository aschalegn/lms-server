package handlers

import (
	"fmt"
	"teching_platform/api/db"
	internals "teching_platform/internal"
	"teching_platform/models"

	"github.com/gofiber/fiber/v2"
)

func GetUserAtFirst(c *fiber.Ctx) error {
	role := c.Params("role")
	token := c.Get("Authorization")
	if token == "" {
		return c.Status(401).SendString("unauthorized")
	}
	student := models.Student{}
	teacher := models.Teacher{}

	if email, err := internals.ParseJwt(token); err == nil {
		switch role {
		case "student":
			if rows, err := db.DB.Query("SELECT * FROM students WHERE email = $1 Limit 1", email); err == nil {
				defer rows.Close()
				for rows.Next() {
					err = rows.Scan(
						&student.Id, &student.First_name,
						&student.Last_name, &student.Email,
						&student.Phone, &student.Address,
						&student.Password, &student.Image, &student.Created_at, &student.Updated_at)
				}
				if err != nil {
					fmt.Println(err)
				}
				return c.Status(200).JSON(student)
			}

		case "techer":
			rows, err := db.DB.Query("SELECT * FROM teachers WHERE email = $1 Limit 1", token)
			if err != nil {
				fmt.Println(err)
			}
			defer rows.Close()
			for rows.Next() {
				rows.Scan(&teacher.Id, &teacher.First_name,
					&teacher.Last_name, &teacher.Email,
					&teacher.Phone, &teacher.Address,
					&teacher.Password, &teacher.Image, &teacher.Created_at, &teacher.Updated_at)
			}
			return c.JSON(teacher)
		}
	}
	return c.Status(401).SendString("UnAuthorized")
}
