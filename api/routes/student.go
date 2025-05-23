package routes

import (
	"net/http"
	"teching_platform/api/handlers"
)

func StudentMux() http.Handler {
	studentMux := http.NewServeMux()
	studentMux.HandleFunc("POST /add", handlers.AddNewStudent)
	studentMux.HandleFunc("GET /", handlers.GetStudentsList)
	studentMux.HandleFunc("GET /{id}", handlers.GetSingleStudent)
	studentMux.HandleFunc("PATCH /{id}", handlers.UpdateStudent)
	studentMux.HandleFunc("POST /login", handlers.LogInStudent)

	return http.StripPrefix("/api/v1/students", studentMux)
}
