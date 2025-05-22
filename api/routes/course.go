package routes

import (
	"net/http"
	"teching_platform/api/handlers"
)

func CourseMux() http.Handler {
	courseMux := http.NewServeMux()
	courseMux.HandleFunc("POST /add", handlers.AddNewCourse)
	courseMux.HandleFunc("GET /", handlers.GetCoursesList)
	courseMux.HandleFunc("GET /{id}", handlers.GetSingleCourse)
	courseMux.HandleFunc("GET /{id}/full", handlers.GetFullCourse)

	return http.StripPrefix("/api/v1/courses", courseMux)
}
