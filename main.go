package main

import (
	"fmt"
	"log"
	"net/http"
	"teching_platform/api/db"
	middlewares "teching_platform/api/middleware"
	"teching_platform/api/routes"
	internals "teching_platform/internal"

	"github.com/rs/cors"
)

func main() {
	fmt.Println("app started")
	db.Init()
	internals.MigrateDb()
	router := http.NewServeMux()
	PortString := ":2000"
	handlers := cors.New(cors.Options{
		AllowCredentials: true,
		AllowedHeaders:   []string{"Content-Type", "Authorization", "x-api-key"},
		AllowOriginFunc: func(origin string) bool {
			return true
		},
		AllowedMethods: []string{"GET", "POST", "HEAD", "PUT", "DELETE", "PATCH", "OPTIONS"},
	}).Handler(router)

	server := http.Server{
		Addr:    PortString,
		Handler: middlewares.LoggerMiddleware(handlers),
	}

	// // Testing Api Chats
	// var GoogleAi = ai.AiAssistane{
	// 	Provider: "google",
	// 	APIKEY:   internals.Config["GEMINI_API_KEY"].(string),
	// 	BaseUrl:  "https://generativelanguage.googleapis.com/v1beta/models/gemini-2.0-flash:generateContent",
	// }

	// GoogleAi.SendRequest()

	router.Handle("/api/v1/students/", routes.StudentMux())
	router.Handle("/api/v1/user/", routes.UserMux())
	router.Handle("/api/v1/instructors/", routes.InstructorMux())
	router.Handle("/api/v1/courses/", middlewares.AuthUser(routes.CourseMux()))
	router.Handle("/api/v1/classes/", middlewares.AuthUser(routes.ClassMux()))
	router.Handle("/api/v1/assignments/", middlewares.AuthUser(routes.AssignmentMux()))
	router.Handle("/api/v1/lessons/", middlewares.AuthUser(routes.LessonMux()))
	router.Handle("/api/v1/materials/", middlewares.AuthUser(routes.MediaMux()))
	router.Handle("/api/v1/modules/", middlewares.AuthUser(routes.ModuleMux()))
	router.Handle("/api/v1/questions/", middlewares.AuthUser(routes.QuestionsMux()))
	router.Handle("/api/v1/quizs/", middlewares.AuthUser(routes.QuizMux()))
	router.Handle("/api/v1/sessions/", middlewares.AuthUser(routes.SessionMux()))
	log.Fatal(server.ListenAndServe())
}
