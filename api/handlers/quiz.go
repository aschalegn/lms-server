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

func AddNewQuiz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var quiz models.Quiz
	body, err := io.ReadAll(r.Body)
	if err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.Unmarshal(body, &quiz); err != nil {
		fmt.Printf("Error parsing quiz %v", err)
		utils.SendErrorResponse(w, "Error parsing quiz", http.StatusBadRequest)
		return
	}

	insertedId := db.DB.Create(&quiz)
	db.DB.First(&quiz, insertedId)
	println(insertedId)

	utils.SendOkResponse(w, quiz)
}

func GetAllQuizs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	quizs := []models.Quiz{}
	err := db.DB.Model(&models.Quiz{}).Find(&quizs).Preload("Quetions").Error
	if err != nil {
		utils.SendErrorResponse(w, "Error retrieving quizzes", http.StatusInternalServerError)
		return
	}

	utils.SendOkResponse(w, quizs)
}

func GetQuiz(w http.ResponseWriter, r *http.Request) {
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

	quiz := []models.Quiz{}
	db.DB.Model(&models.Quiz{}).Preload("Quetions").Preload("Quetions.Options").Find(&quiz, id)

	if len(quiz) == 0 {
		utils.SendErrorResponse(w, "Quiz not found", http.StatusNotFound)
		return
	}

	utils.SendOkResponse(w, quiz[0])
}

func UpdateQuiz(w http.ResponseWriter, r *http.Request) {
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

	var quiz models.Quiz
	body, err := io.ReadAll(r.Body)
	if err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.Unmarshal(body, &quiz); err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	db.DB.Model(&quiz).Where("id= ?", id).Updates(&quiz)

	utils.SendOkResponse(w, quiz)
}

func DeleteQuiz(w http.ResponseWriter, r *http.Request) {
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

	db.DB.Delete(&models.Quiz{}, id)

	w.WriteHeader(http.StatusOK)
}
