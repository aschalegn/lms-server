package routes

import (
	"net/http"
	"teching_platform/api/handlers"
)

func ClassMux() http.Handler {
	classMux := http.NewServeMux()
	classMux.HandleFunc("POST /add", handlers.CreateClass)
	classMux.HandleFunc("GET /", handlers.GetClassList)
	classMux.HandleFunc("GET /{id}", handlers.GetFullClass)
	classMux.HandleFunc("GET /students", handlers.GetClassStudentsList)
	classMux.HandleFunc("POST /add_student/{id}", handlers.AddStudentToClass)
	classMux.HandleFunc("DELETE /{id}", handlers.DeleteClass)
	return http.StripPrefix("/api/v1/classes", classMux)
}
