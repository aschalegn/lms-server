package handlers

import (
	"net/http"
	"strings"
	"teching_platform/api/db"
	"teching_platform/api/utils"
	internals "teching_platform/internal"
	"teching_platform/models"
)

func GetUserAtFirst(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Assuming path param is extracted elsewhere
	role := r.PathValue("role") // Go 1.22+ supports this; use your router's method if different

	student := models.Student{}
	instructor := models.Instructor{}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		utils.SendErrorResponse(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	tokenParts := strings.Split(authHeader, " ")
	if len(tokenParts) != 2 {
		utils.SendErrorResponse(w, "Invalid token format", http.StatusUnauthorized)
		return
	}

	tokenStr := tokenParts[1]

	email, err := internals.ParseJwt(tokenStr)
	if err != nil {
		utils.SendErrorResponse(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	switch role {
	case "student":
		err = db.DB.Model(student).Where("email=?", email).First(&student).Error
		if err == nil {
			utils.SendOkResponse(w, student)
		} else {
			utils.SendErrorResponse(w, "Unauthorized", http.StatusUnauthorized)
		}
	case "instructor":
		err = db.DB.Model(instructor).Where("email=?", email).First(&instructor).Error
		if err == nil {
			utils.SendOkResponse(w, instructor)
		} else {
			utils.SendErrorResponse(w, "Unauthorized", http.StatusUnauthorized)
		}
	default:
		utils.SendErrorResponse(w, "Invalid role", http.StatusBadRequest)
	}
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
