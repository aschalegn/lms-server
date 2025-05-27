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

func AddNewAssigment(w http.ResponseWriter, r *http.Request) {
	var assigment models.Assigment

	if err := json.NewDecoder(r.Body).Decode(&assigment); err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	log.Println(assigment.CourseID, assigment.Name)

	if err := db.DB.Create(&assigment).Error; err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, "Bad request", http.StatusBadRequest)
		return
	}

	utils.SendOkResponse(w, assigment)
}

func GetAssigmentsList(w http.ResponseWriter, r *http.Request) {
	assigments := []models.Assigment{}
	query := r.URL.Query()
	courseID := query.Get("courseId")

	var from, limit int

	if fromStr := query.Get("from"); fromStr != "" {
		i, _ := strconv.Atoi(fromStr)
		from = i
	} else {
		from = 0
	}

	if limitStr := query.Get("limit"); limitStr != "" {
		i, _ := strconv.Atoi(limitStr)
		limit = i
	} else {
		limit = 20
	}

	var err error
	if courseID != "" {
		err = db.DB.Model(&assigments).Preload("Course").Preload("Module").Where("course_id=?", courseID).Where("course_id=?", courseID).Offset(from).Limit(limit).Find(&assigments).Error
	} else {
		err = db.DB.Model(&assigments).Preload("Course").Preload("Module").Offset(from).Limit(limit).Find(&assigments).Error
	}
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, "Bad request", http.StatusBadRequest)
		return
	}
	utils.SendOkResponse(w, assigments)
}

func GetSingleAssigment(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	assigment := models.Assigment{}
	err = db.DB.Where("id =? ", idInt).Preload("Course").Find(&assigment).Error
	if err != nil {
		http.Error(w, "Not found", http.StatusBadRequest)
		return
	}

	utils.SendOkResponse(w, assigment)
}

func UpdateAssigment(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var assigment models.Assigment
	err = json.NewDecoder(r.Body).Decode(&assigment)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	err = db.DB.Where(idInt).Updates(&assigment).Error
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.SendOkResponse(w, assigment)
}
