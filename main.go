package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"teching_platform/api/db"
	middlewares "teching_platform/api/middleware"
	"teching_platform/api/routes"

	"github.com/rs/cors"
)

func main() {
	fmt.Println("app started")
	db.Init()
	router := http.NewServeMux()
	PortString := ":2000"
	handlers := cors.New(cors.Options{
		AllowCredentials: true,
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowOriginFunc: func(origin string) bool {
			return true
		},
		AllowedMethods: []string{"GET", "POST", "HEAD", "PUT", "DELETE", "PATCH", "OPTIONS"},
	}).Handler(router)

	server := http.Server{
		Addr:    PortString,
		Handler: middlewares.LoggerMiddleware(handlers),
	}

	router.Handle("/api/v1/students/", routes.StudentMux())
	router.HandleFunc("/api/v1/test", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode("jhgfgvhbjnkml")
	})
	router.Handle("/api/v1/instructors/", routes.InstructorMux())
	router.Handle("/api/v1/courses/", routes.CourseMux())
	router.Handle("/api/v1/classes/", routes.ClassMux())
	router.Handle("/api/v1/assigments/", routes.AssignmentMux())
	router.Handle("/api/v1/lessons/", routes.LessonMux())
	router.Handle("/api/v1/media/", routes.MediaMux())
	router.Handle("/api/v1/questions/", routes.QuestionsMux())
	router.Handle("/api/v1/modules/", routes.ModuleMux())
	log.Fatal(server.ListenAndServe())
}
