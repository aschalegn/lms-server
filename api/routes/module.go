package routes

import (
	"net/http"
	"teching_platform/api/handlers"
)

func ModuleMux() http.Handler {
	moduleMux := http.NewServeMux()
	moduleMux.HandleFunc("POST /add", handlers.AddNewModule)
	moduleMux.HandleFunc("GET /", handlers.GetModulesList)
	moduleMux.HandleFunc("GET /{id}", handlers.GetSingleModule)

	return http.StripPrefix("/api/v1/modules", moduleMux)
}
