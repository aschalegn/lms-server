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

func AddNewLesson(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var lesson models.Lesson
	body, err := io.ReadAll(r.Body)
	if err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.Unmarshal(body, &lesson); err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// fmt.Println(lesson.Material)
	fmt.Println(lesson.Module)
	db.DB.Create(&lesson)
	utils.SendOkResponse(w, lesson)
}

func GetLessonsList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	lessons := []models.Lesson{}
	query := r.URL.Query()
	courseID := query.Get("course_id")

	var from, limit int

	if fromStr := query.Get("from"); fromStr != "" {
		fromInt, err := strconv.Atoi(fromStr)
		if err != nil {
			from = 0
		} else {
			from = fromInt
		}
	}

	if limitStr := query.Get("limit"); limitStr != "" {
		limitInt, err := strconv.Atoi(limitStr)
		if err != nil {
			limit = 20
		} else {
			limit = limitInt
		}
	}

	err := db.DB.Offset(from).Limit(limit).Where("course= ?", courseID).Find(&lessons).Error
	if err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Access-Control-Expose-Headers", "Content-Range")
	w.Header().Set("Content-Range", "lessons %d-%d/200")
	utils.SendOkResponse(w, lessons)
}

func GetSingleLesson(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Assuming path param is extracted elsewhere, similar to the assignment handlers
	idStr := r.PathValue("id") // Go 1.22+ supports this; use your router's method if different
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendErrorResponse(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	lesson := models.Lesson{}
	err = db.DB.Model(&lesson).Preload("Material").Where("id= ?", id).First(&lesson).Error
	if err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusNotFound)
		return
	}

	utils.SendOkResponse(w, lesson)
}

func UpdateLesson(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPatch {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Assuming path param is extracted elsewhere, similar to GetSingleLesson
	idStr := r.PathValue("id") // Go 1.22+ supports this; use your router's method if different

	var lesson models.Lesson
	body, err := io.ReadAll(r.Body)
	if err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.Unmarshal(body, &lesson); err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = db.DB.Model(&lesson).Where("id", idStr).Updates(&lesson).Error
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	utils.SendOkResponse(w, lesson)
}
