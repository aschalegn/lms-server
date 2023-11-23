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
		err = db.GormDB.Model(student).Where("email=?", email).First(&student).Error
		if err != nil {
			fmt.Println(err)
			return c.SendStatus(400)
			// panic(err)
		}
		c.Locals("user", &student)
	case "instructor":
		err = db.GormDB.Model(instructor).Where("email=?", email).First(&instructor).Error
		if err != nil {
			fmt.Println(err)
			return c.SendStatus(401)
		}
		c.Locals("user", &instructor)
	}
	return c.Next()
}
