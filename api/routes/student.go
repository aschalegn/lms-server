package routes

import (
	"net/http"
	"teching_platform/api/handlers"
)

func StudentMux() http.Handler {
	studentMux := http.NewServeMux()
	studentMux.HandleFunc("POST /", handlers.AddNewStudent)
	studentMux.HandleFunc("GET /", handlers.GetStudentsList)
	studentMux.HandleFunc("POST /login", handlers.LogInStudent)

	return http.StripPrefix("/api/v1/students", studentMux)
}
