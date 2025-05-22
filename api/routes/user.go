package routes

import (
	"net/http"
	"teching_platform/api/handlers"
	middlewares "teching_platform/api/middleware"
)

func UserMux() http.Handler {
	userMux := http.NewServeMux()
	userMux.Handle("GET /{role}", middlewares.AuthUser(http.HandlerFunc(handlers.GetUserAtFirst)))
	userMux.HandleFunc("POST /login", handlers.LogInUser)
	return http.StripPrefix("/api/v1/user", userMux)
}
