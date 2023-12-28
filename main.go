package main

import (
	"fmt"
	"log"
	"teching_platform/api/db"
	"teching_platform/api/handlers"
	middlewares "teching_platform/api/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	fmt.Println("app started")
	app := fiber.New(fiber.Config{BodyLimit: 10 * 1024 * 1024})
	db.Init()
	app.Use(cors.New(cors.Config{
		AllowCredentials: true,
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,HEAD,PUT,DELETE,PATCH",
	}))
	app.Get("/api/v1/test", func(c *fiber.Ctx) error {
		return c.Status(200).JSON("it works")
	})
	app.Get("/api/v1/user/:role", handlers.GetUserAtFirst)
	createRoutes(app)
	log.Fatal(app.Listen("localhost:2000"))
}

func createRoutes(app *fiber.App) {
	// students route
	studentRoutes :=
		app.Group("/api/v1/students", func(c *fiber.Ctx) error {
			return c.Next()
		})
	studentRoutes.Post("/", handlers.AddNewStudent)
	studentRoutes.Get("/", handlers.GetStudentsList)
	studentRoutes.Get("/login", handlers.LogInStudent)
	studentRoutes.Get("/:id", handlers.GetSinglestudent)

	classRoutes :=
		app.Group("/api/v1/classes", func(c *fiber.Ctx) error {
			return c.Next()
		})
	classRoutes.Post("/", handlers.CreateClass)
	classRoutes.Get("/", handlers.GetClassList)
	classRoutes.Get("/:id", handlers.GetFullClass)
	classRoutes.Get("/students/:studentId", handlers.GetClassStudentsList)
	classRoutes.Post("/add_student/:classId", handlers.AddStudentToClass)
	classRoutes.Post("/:classId/:courseId", handlers.AddCourseToClass)

	// instructor route
	instructorRoutes := app.Group("/api/v1/instructors", func(c *fiber.Ctx) error {
		return c.Next()
	})
	instructorRoutes.Post("/", handlers.AddNewInstructor)
	instructorRoutes.Get("/", handlers.GetInstructorsList)
	instructorRoutes.Get("/login", handlers.LogInInstructor)
	instructorRoutes.Get("/detail/:id", handlers.GetSingleInstructor)

	app.Use("*", middlewares.AuthUser)

	// courses route
	courseRoutes :=
		app.Group("/api/v1/courses", func(c *fiber.Ctx) error {
			return c.Next()
		})
	courseRoutes.Get("/", handlers.GetCoursesList)
	courseRoutes.Post("/", handlers.Add_new_course)
	courseRoutes.Get("/:id", handlers.GetSingleCourse)
	courseRoutes.Get("/:id/full", handlers.GetFullCourse)
	courseRoutes.Patch("/:id", handlers.UpdateCourse)
	courseRoutes.Patch("/:id/enroll", handlers.EnrollToCourse)
	courseRoutes.Get("/list/mycourses", handlers.GetMyCourses)
	courseRoutes.Get("/by_class/:classId", handlers.GetCoursesByClass)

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

	// Assigments route
	assigmentsRoutes := app.Group("/api/v1/assigments", func(c *fiber.Ctx) error {
		return c.Next()
	})

	assigmentsRoutes.Post("/", handlers.AddNewAssigment)
	assigmentsRoutes.Get("/", handlers.GetAssigmentsList)
	assigmentsRoutes.Get("/:id", handlers.GetSingleAssigment)
	assigmentsRoutes.Patch("/:id", handlers.UpdateAssigment)

	// Quetions route
	quetionsRoutes := app.Group("/api/v1/quetions", func(c *fiber.Ctx) error {
		return c.Next()
	})

	quetionsRoutes.Post("/", handlers.AddNewQuetion)
	quetionsRoutes.Get("/", handlers.GetAllQuetions)
	quetionsRoutes.Get("/:id", handlers.GetQuetion)
	quetionsRoutes.Patch("/:id", handlers.UpdateQuetion)
	quetionsRoutes.Delete("/:id", handlers.DeleteQuetion)

	// Quizs route
	quizsRoutes := app.Group("/api/v1/quizs", func(c *fiber.Ctx) error {
		return c.Next()
	})

	quizsRoutes.Post("/", handlers.AddNewQuiz)
	quizsRoutes.Get("/", handlers.GetAllQuizs)
	quizsRoutes.Get("/:id", handlers.GetQuiz)
	quizsRoutes.Patch("/:id", handlers.UpdateQuiz)
	quizsRoutes.Delete("/:id", handlers.DeleteQuiz)

	// Handling files on the systems
	materialRoutes := app.Group("/api/v1/materials", func(c *fiber.Ctx) error {
		return c.Next()
	})

	materialRoutes.Post("/", handlers.UploadFile)
	materialRoutes.Get("/", handlers.GetMaterialList)
}
