package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"teching_platform/api/db"
	"teching_platform/api/utils"
	"teching_platform/models"
)

func AddNewQuetion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var quetion models.Quetion
	body, err := io.ReadAll(r.Body)
	if err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.Unmarshal(body, &quetion); err != nil {
		fmt.Printf("Error parsing quetion %v", err)
		utils.SendErrorResponse(w, "Error parsing quetion", http.StatusBadRequest)
		return
	}

	insertedId := db.DB.Create(&quetion)
	db.DB.First(&quetion, insertedId).Preload("QOption")

	utils.SendOkResponse(w, quetion)
}

func GetAllQuetions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	quetions := []models.Quetion{}
	err := db.DB.Find(&quetions)
	if err != nil {
		utils.SendErrorResponse(w, "Error retrieving questions", http.StatusInternalServerError)
		return
	}

	utils.SendOkResponse(w, quetions)
}

func GetQuetion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Assuming path param is extracted elsewhere
	idStr := r.PathValue("id") // Go 1.22+ supports this; use your router's method if different
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendErrorResponse(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	quetion := models.Quetion{}
	db.DB.First(&quetion, id)

	utils.SendOkResponse(w, quetion)
}

func UpdateQuetion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPatch {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Assuming path param is extracted elsewhere
	idStr := r.PathValue("id") // Go 1.22+ supports this; use your router's method if different
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendErrorResponse(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var quetion models.Quetion
	body, err := io.ReadAll(r.Body)
	if err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.Unmarshal(body, &quetion); err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	db.DB.Model(&quetion).Where("id=?", id).Updates(&quetion)

	utils.SendOkResponse(w, quetion)
}

func DeleteQuetion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Assuming path param is extracted elsewhere
	idStr := r.PathValue("id") // Go 1.22+ supports this; use your router's method if different
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendErrorResponse(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	db.DB.Delete(&models.Quetion{}, id)

	w.WriteHeader(http.StatusOK)
}
