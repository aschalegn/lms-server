package routes

import (
	"net/http"
	"teching_platform/api/handlers"
)

func MediaMux() http.Handler {
	mediaMux := http.NewServeMux()
	mediaMux.HandleFunc("POST /add", handlers.UploadFile)
	mediaMux.HandleFunc("GET /", handlers.GetMaterialList)
	mediaMux.HandleFunc("GET /{id}", handlers.GetMaterial)
	mediaMux.HandleFunc("PATCH /{id}", handlers.UpdateMaterial)
	return http.StripPrefix("/api/v1/materials", mediaMux)
}
