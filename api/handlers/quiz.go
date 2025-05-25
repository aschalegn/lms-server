package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"teching_platform/api/db"
	"teching_platform/api/utils"
	"teching_platform/models"
)

func AddNewQuiz(w http.ResponseWriter, r *http.Request) {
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

	err = db.DB.Create(&quiz).Error
	if err != nil {
		utils.SendErrorResponse(w, "Error Creating Quz quiz", http.StatusBadRequest)
	}
	utils.SendOkResponse(w, quiz)
}

func GetAllQuizs(w http.ResponseWriter, r *http.Request) {
	quizs := []models.Quiz{}
	err := db.DB.Model(&models.Quiz{}).Preload("Quetions").Find(&quizs).Error
	if err != nil {
		utils.SendErrorResponse(w, "Error retrieving quizzes", http.StatusInternalServerError)
		return
	}
	utils.SendOkResponse(w, quizs)
}

func GetQuiz(w http.ResponseWriter, r *http.Request) {
	quiz := models.Quiz{}
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendErrorResponse(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	// .Preload("Quetions.Options")
	err = db.DB.Model(&models.Quiz{}).Preload("Quetions").First(&quiz, id).Error
	if err != nil {
		utils.SendErrorResponse(w, "Quiz not found", http.StatusNotFound)
		return
	}
	log.Printf("lkjhgchvb %v", quiz.Quetions)
	utils.SendOkResponse(w, quiz)
}

func UpdateQuiz(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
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
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendErrorResponse(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	db.DB.Delete(&models.Quiz{}, id)

	w.WriteHeader(http.StatusOK)
}
