package routes

import (
	"teching_platform/api/handlers"

	"github.com/gofiber/fiber/v2"
)

func StudentRouter(c *fiber.Ctx) error {
	app := c.App()
	app.Post("/", handlers.AddNewStudent)
	app.Get("/", handlers.GetStudentsList)
	app.Get("/", handlers.LogInStudent)
	return nil
}
