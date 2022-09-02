package routes

import (
	"teching_platform/api/handlers"

	"github.com/gofiber/fiber/v2"
)

func CourseRouter(c *fiber.Ctx) error {
	app := c.App()
	app.Post("/", handlers.Add_new_course)
	app.Get("/", handlers.GetCoursesList)
	app.Get("/:id", handlers.GetSingleCourse)
	return nil
}
