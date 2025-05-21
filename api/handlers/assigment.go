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

func AddNewAssigment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var assigment models.Assigment
	body, err := io.ReadAll(r.Body)
	if err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.Unmarshal(body, &assigment); err != nil {
		utils.SendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := db.DB.Model(&assigment).Create(assigment).Error; err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, "Bad request", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(assigment)
}

func GetAssigmentsList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.SendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	assigments := []models.Assigment{}
	query := r.URL.Query()
	courseID := query.Get("course_id")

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

	err := db.DB.Model(&assigments).Where("courseId=?", courseID).Offset(from).Limit(limit)
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, "Bad request", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Expose-Headers", "Content-Range")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(assigments)
	utils.SendOkResponse(w, assigments)
}

func GetSingleAssigment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Assuming path param is extracted elsewhere, for example using gorilla/mux or httprouter
	// This example assumes ID is passed as /assignments/{id} and parsed before this handler
	idStr := r.PathValue("id") // Go 1.22+ supports this; use your router's method if different
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	assigment := models.Assigment{}
	err = db.DB.Raw("SELECT * FROM assigments WHERE id=$1", idInt).Scan(&assigment).Error
	if err != nil {
		http.Error(w, "Not found", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(assigment)
}

func UpdateAssigment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPatch {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Assuming path param is extracted elsewhere, similar to GetSingleAssigment
	idStr := r.PathValue("id") // Go 1.22+ supports this; use your router's method if different
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var assigment models.Assigment
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := json.Unmarshal(body, &assigment); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonImage, err := json.Marshal(&assigment.Image)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = db.DB.Raw("UPDATE assigments SET title=$1, description=$2, image=$3, course=$4, duration=$5, material=$6 WHERE id=$7",
		&assigment.Name, &assigment.Description, &assigment.Image, &assigment.Course, &assigment.Duration, jsonImage, idInt).Scan(&assigment).Rows()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(assigment)
}
