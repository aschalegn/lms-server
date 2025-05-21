package routes

import (
	"net/http"
	"teching_platform/api/handlers"
)

func UserMux() http.Handler {
	userMux := http.NewServeMux()
	userMux.HandleFunc("GET /:role", handlers.GetUserAtFirst)
	userMux.HandleFunc("POST /login", handlers.LogInUser)
	return http.StripPrefix("/api/v1/users", userMux)
}
