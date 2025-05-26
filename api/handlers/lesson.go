package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"teching_platform/api/db"
	"teching_platform/api/utils"
	"teching_platform/models"
)

func AddNewLesson(w http.ResponseWriter, r *http.Request) {
	var lesson models.Lesson
	err := json.NewDecoder(r.Body).Decode(&lesson)
	if err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = db.DB.Create(&lesson).Error
	if err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	utils.SendOkResponse(w, lesson)
}

func GetLessonsList(w http.ResponseWriter, r *http.Request) {
	lessons := []models.Lesson{}
	query := r.URL.Query()
	var from int = 0
	var limit int = 20

	moduleID := query.Get("module")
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
	err := db.DB.Model(&models.Lesson{}).Offset(from).Limit(limit).Where("module = ?", moduleID).Find(&lessons).Error
	if err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}
	utils.SendOkResponse(w, lessons)
}

func GetSingleLesson(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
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
	idStr := r.PathValue("id")

	var lesson models.Lesson
	err := json.NewDecoder(r.Body).Decode(&lesson)
	// body, err := io.ReadAll(r.Body)
	// if err != nil {
	// 	utils.SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
	// 	return
	// }
	// if err := json.Unmarshal(body, &lesson); err != nil {
	// 	utils.SendErrorResponse(w, err.Error(), http.StatusBadRequest)
	// 	return
	// }

	log.Println(lesson)
	err = db.DB.Model(&lesson).Where("id", idStr).Updates(&lesson).Error
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	utils.SendOkResponse(w, lesson)
}

func DeleteLesson(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := db.DB.Delete(&models.Lesson{}, map[string]any{"id": id}).Error
	if err != nil {
		log.Println(err.Error())
		utils.SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
	}
	utils.SendOkResponse(w, map[string]string{"message": "Lesson Deleted Successfully"})
}
