package handlers

import (
	"strings"
	"teching_platform/api/db"
	internals "teching_platform/internal"
	"teching_platform/models"

	"github.com/gofiber/fiber/v2"
)

func GetUserAtFirst(c *fiber.Ctx) error {
	role := c.Params("role")
	student := models.Student{}
	instructor := models.Instructor{}
	token := c.Get("Authorization")
	if token == "" {
		return c.Status(401).SendString("unauthorized")
	}

	tokenStr := strings.Split(token, " ")[1]

	if email, err := internals.ParseJwt(tokenStr); err == nil {
		switch role {
		case "student":
			err = db.GormDB.Model(student).Where("email=?", email).First(&student).Error
			if err == nil {
				return c.Status(200).JSON(student)
			} else {
				return c.Status(401).SendString("Unautorized")
			}
		case "instructor":
			err = db.GormDB.Model(instructor).Where("email=?", email).First(&instructor).Error
			if err == nil {
				return c.Status(200).JSON(instructor)
			} else {
				return c.Status(401).SendString("Unautorized")
			}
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
