package routes

import (
	"net/http"
	"teching_platform/api/handlers"
)

func QuestionsMux() http.Handler {
	questionsMux := http.NewServeMux()
	questionsMux.HandleFunc("POST /add", handlers.AddNewQuetion)
	questionsMux.HandleFunc("GET /", handlers.GetAllQuetions)
	questionsMux.HandleFunc("GET /{id}", handlers.GetQuetion)
	questionsMux.HandleFunc("PUT /{id}", handlers.UpdateQuetion)
	questionsMux.HandleFunc("DELETE /{id}", handlers.DeleteQuetion)
	return http.StripPrefix("/api/v1/questions", questionsMux)
}
