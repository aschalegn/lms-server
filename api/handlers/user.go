package handlers

import (
	"fmt"
	"strings"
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
	tokenStr := strings.Split(token, " ")[1]
	student := models.Student{}
	instructor := models.Instructor{}

	if email, err := internals.ParseJwt(tokenStr); err == nil {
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
					if err != nil {
						fmt.Println(err)
					}
				}
				return c.Status(200).JSON(student)
			}

		case "instructor":
			rows, err := db.DB.Query("SELECT * FROM instructors WHERE email = $1 Limit 1", token)
			if err != nil {
				fmt.Println(err)
			}
			defer rows.Close()
			for rows.Next() {
				rows.Scan(&instructor.Id, &instructor.First_name,
					&instructor.Last_name, &instructor.Email,
					&instructor.Phone, &instructor.Address,
					&instructor.Password, &instructor.Image, &instructor.Created_at, &instructor.Updated_at)
			}
			return c.JSON(instructor)
		}
	}
	return c.Status(401).SendString("UnAuthorized")
}

func LogInUser(c fiber.Ctx) (interface{}, error) {
	// role := c.Params("role")
	// user := models.Auth{}
	// dom := models.Auth{}

	// if role == "student" {
	// 	user = models.Student{}
	// } else {
	// 	user = models.Instructor{}
	// }
	// user.logIn()
	return models.Student{}, nil
}
