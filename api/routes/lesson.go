package routes

import (
	"net/http"
	"teching_platform/api/handlers"
)

func LessonMux() http.Handler {
	lessonMux := http.NewServeMux()
	lessonMux.HandleFunc("POST /add", handlers.AddNewLesson)
	lessonMux.HandleFunc("GET /", handlers.GetLessonsList)
	lessonMux.HandleFunc("GET /{id}", handlers.GetSingleLesson)
	lessonMux.HandleFunc("PATCH /{id}", handlers.UpdateLesson)
	lessonMux.HandleFunc("DELETE /{id}", handlers.DeleteLesson)
	return http.StripPrefix("/api/v1/lessons", lessonMux)
}
