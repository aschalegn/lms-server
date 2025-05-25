package routes

import (
	"net/http"
	"teching_platform/api/handlers"
)

func QuizMux() http.Handler {
	quizMux := http.NewServeMux()
	quizMux.HandleFunc("POST /add", handlers.AddNewQuiz)
	quizMux.HandleFunc("GET /", handlers.GetAllQuizs)
	quizMux.HandleFunc("GET /{id}", handlers.GetQuiz)
	quizMux.HandleFunc("PUT /{id}", handlers.UpdateQuiz)
	quizMux.HandleFunc("DELETE /{id}", handlers.DeleteQuiz)

	return http.StripPrefix("/api/v1/quizs", quizMux)
}
