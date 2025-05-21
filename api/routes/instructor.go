package routes

import (
	"net/http"
	"teching_platform/api/handlers"
)

func InstructorMux() http.Handler {
	instructorMux := http.NewServeMux()
	instructorMux.HandleFunc("POST /", handlers.AddNewInstructor)
	instructorMux.HandleFunc("GET /", handlers.GetInstructorsList)
	instructorMux.HandleFunc("POST /login", handlers.LogInInstructor)

	return http.StripPrefix("/api/v1/instructors", instructorMux)
}
