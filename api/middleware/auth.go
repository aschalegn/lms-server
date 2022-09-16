package middlewares

import (
	"fmt"
	"strings"
	"teching_platform/api/db"
	internals "teching_platform/internal"
	"teching_platform/models"

	"github.com/gofiber/fiber/v2"
)

func AuthUser(c *fiber.Ctx) error {
	token := c.Get("Authorization")
	tokenStr := strings.Split(token, " ")[1]
	role := c.Query("role")
	email, err := internals.ParseJwt(tokenStr)
	if err != nil {
		return c.Status(401).SendString("unauthorized")
	}
	student := models.Student{}
	instructor := models.Instructor{}

	switch role {
	case "student":
		rows, err := db.DB.Query("SELECT * FROM students WHERE email = $1 Limit 1", email)
		if err != nil {
			panic(err)
		}
		defer rows.Close()
		for rows.Next() {
			err = rows.Scan(&student.Id, &student.First_name, &student.Last_name, &student.Email, &student.Phone,
				&student.Image, &student.Created_at, &student.Updated_at, &student.Address, &student.Password)
			if err != nil {
				panic(err)
			}
		}
		c.Locals("user", &student)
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
		c.Locals("user", &instructor)
	}

	return c.Next()

}
