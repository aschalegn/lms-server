package routes

import (
	"net/http"
	"teching_platform/api/handlers"
)

func LessonMux() http.Handler {
	lessonMux := http.NewServeMux()
	lessonMux.HandleFunc("POST /", handlers.AddNewLesson)
	lessonMux.HandleFunc("GET /", handlers.GetLessonsList)
	lessonMux.HandleFunc("GET /:id", handlers.GetSingleLesson)
	lessonMux.HandleFunc("PUT /:id", handlers.UpdateLesson)
	return http.StripPrefix("/api/v1/lessons", lessonMux)
}
