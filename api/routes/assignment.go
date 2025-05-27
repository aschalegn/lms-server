package routes

import (
	"net/http"
	"teching_platform/api/handlers"
)

func AssignmentMux() http.Handler {
	assignmentMux := http.NewServeMux()
	assignmentMux.HandleFunc("POST /add", handlers.AddNewAssigment)
	assignmentMux.HandleFunc("GET /", handlers.GetAssigmentsList)
	assignmentMux.HandleFunc("GET /{id}", handlers.GetSingleAssigment)
	assignmentMux.HandleFunc("PATCH /{id}", handlers.UpdateAssigment)
	return http.StripPrefix("/api/v1/assignments", assignmentMux)
}
