package routes

import (
	"net/http"
	"teching_platform/api/handlers"
)

func SessionMux() http.Handler {
	sessionMux := http.NewServeMux()
	sessionMux.HandleFunc("POST /add", handlers.CreateSession)
	sessionMux.HandleFunc("GET /", handlers.GetSessionList)
	sessionMux.HandleFunc("GET /mine", handlers.GetMySessions)
	sessionMux.HandleFunc("GET /{id}", handlers.GetSession)
	sessionMux.HandleFunc("POST /{id}/start", handlers.StartSession)
	sessionMux.HandleFunc("POST /{id}/next", handlers.NextSessionStep)
	sessionMux.HandleFunc("POST /{id}/end", handlers.EndSession)
	sessionMux.HandleFunc("GET /{id}/roster", handlers.GetSessionRoster)
	sessionMux.HandleFunc("POST /{id}/join", handlers.JoinSession)
	sessionMux.HandleFunc("GET /{id}/live", handlers.GetSessionLive)
	sessionMux.HandleFunc("POST /{id}/answers", handlers.SubmitSessionAnswers)
	return http.StripPrefix("/api/v1/sessions", sessionMux)
}
