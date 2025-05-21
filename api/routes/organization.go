package routes

import (
	"net/http"
	"teching_platform/api/handlers"
)

func OrganizationMux() http.Handler {
	organizationMux := http.NewServeMux()
	organizationMux.HandleFunc("POST /", handlers.AddNewOrganization)
	organizationMux.HandleFunc("GET /", handlers.GetOrganizationsList)
	organizationMux.HandleFunc("GET /:id", handlers.GetSingleOrganization)
	return http.StripPrefix("/api/v1/organizations", organizationMux)
}
