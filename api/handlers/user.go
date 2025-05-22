package handlers

import (
	"net/http"
	"teching_platform/api/utils"
	"teching_platform/models"
)

func GetUserAtFirst(w http.ResponseWriter, r *http.Request) {
	var user = r.Context().Value("currentUser") //reflect
	utils.SendOkResponse(w, user)
}

func LogInUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// TODO: Implement user login
	// The original function was incomplete, returning only models.Student{}, nil

	student := models.Student{}
	utils.SendOkResponse(w, student)
}
