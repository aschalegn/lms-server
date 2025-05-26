package routes

import (
	"net/http"
	"teching_platform/api/handlers"
)

func CourseMux() http.Handler {
	courseMux := http.NewServeMux()
	courseMux.HandleFunc("POST /add", handlers.AddNewCourse)
	courseMux.HandleFunc("GET /", handlers.GetCoursesList)
	courseMux.HandleFunc("GET /list/mycourses", handlers.GetMyCourses)
	courseMux.HandleFunc("GET /by_class", handlers.GetCoursesByClass)
	courseMux.HandleFunc("GET /{id}", handlers.GetSingleCourse)
	courseMux.HandleFunc("PATCH /{id}", handlers.UpdateCourse)
	courseMux.HandleFunc("GET /{id}/full", handlers.GetFullCourse)
	courseMux.HandleFunc("PATCH /{id}/enroll", handlers.AddStudentToCourse)

	return http.StripPrefix("/api/v1/courses", courseMux)
}
