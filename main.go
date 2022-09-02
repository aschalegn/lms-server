package main

import (
	"fmt"
	"log"
	"teching_platform/api/db"
	"teching_platform/api/handlers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	fmt.Println("app started")
	app := fiber.New()
	db.ConnectToDB()
	app.Use(cors.New(cors.Config{
		AllowCredentials: true,
	}))

	app.Get("/api/v1/user/:role", handlers.GetUserAtFirst)

	// app.Use("*", internals.AuthUser)

	// students route
	studentRoutes :=
		app.Group("/api/v1/students", func(c *fiber.Ctx) error {
			return c.Next()
		})
	studentRoutes.Post("/", handlers.AddNewStudent)
	studentRoutes.Get("/", handlers.GetStudentsList)
	studentRoutes.Get("/login", handlers.LogInStudent)
	studentRoutes.Get("/:id", handlers.GetSinglestudent)

	// teacher route
	teacherRoutes := app.Group("/api/v1/teachers", func(c *fiber.Ctx) error {
		return c.Next()
	})
	teacherRoutes.Post("/", handlers.AddNewTeacher)
	teacherRoutes.Get("/", handlers.GetTeachersList)
	teacherRoutes.Get("/:id", handlers.GetSingleTeacher)

	// courses route
	courseRoutes :=
		app.Group("/api/v1/courses", func(c *fiber.Ctx) error {
			return c.Next()
		})
	courseRoutes.Post("/", handlers.Add_new_course)
	courseRoutes.Get("/", handlers.GetCoursesList)
	courseRoutes.Get("/:id", handlers.GetSingleCourse)
	courseRoutes.Get("/:id/full", handlers.GETFullCourse)
	courseRoutes.Patch("/:id", handlers.UpdateCourse)

	// modules route
	moduleRoutes := app.Group("/api/v1/modules", func(c *fiber.Ctx) error {
		return c.Next()
	})

	moduleRoutes.Post("/", handlers.AddNewModule)
	moduleRoutes.Get("/", handlers.GetModulesList)
	moduleRoutes.Get("/:id", handlers.GetSingleModule)
	moduleRoutes.Patch("/:id", handlers.UpdateModule)

	// lessons route
	lessonsRoutes := app.Group("/api/v1/lessons", func(c *fiber.Ctx) error {
		return c.Next()
	})

	lessonsRoutes.Post("/", handlers.AddNewLesson)
	lessonsRoutes.Get("/", handlers.GetLessonsList)
	lessonsRoutes.Get("/:id", handlers.GetSingleLesson)
	lessonsRoutes.Patch("/:id", handlers.UpdateLesson)

	log.Fatal(app.Listen("localhost:2000"))
}
