package handlers

import (
	"net/http"
	"teching_platform/api/utils"
)

func AddNewOrganization(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// TODO: Implement organization creation
	utils.SendOkResponse(w, nil)
}

func GetOrganizationsList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// TODO: Implement organizations listing
	utils.SendOkResponse(w, nil)
}

func GetSingleOrganization(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// TODO: Implement getting a single organization
	utils.SendOkResponse(w, nil)
}
