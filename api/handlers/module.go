package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"teching_platform/api/db"
	"teching_platform/api/utils"
	"teching_platform/models"
)

func AddNewModule(w http.ResponseWriter, r *http.Request) {
	module := models.Module{}

	err := json.NewDecoder(r.Body).Decode(&module)
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, map[string]any{"msg": "kjhbn"}, http.StatusInternalServerError)
		return
	}
	err = db.DB.Create(&module).Error
	if err != nil {
		fmt.Println(err)
	}
	utils.SendOkResponse(w, module)
}

func GetModulesList(w http.ResponseWriter, r *http.Request) {
	modules := []models.Module{}
	courseID := r.URL.Query().Get("courseId")
	var from int
	limit := 20
	query := r.URL.Query()
	if query.Get("from") != "" {
		fromInt, err := strconv.Atoi(query.Get("from"))
		if err != nil {
			from = 0
		}
		from = fromInt
	}
	if query.Get("limit") != "" {
		limitInt, err := strconv.Atoi(query.Get("limit"))
		if err != nil {
			limit = 0
		}
		limit = limitInt
	}
	db.DB.Model(&modules).Preload("Lessons").Where("course= ?", courseID).Offset(from).Limit(limit).Find(&modules)

	utils.SendOkResponse(w, modules)
}

func GetSingleModule(w http.ResponseWriter, r *http.Request) {
	module := models.Module{}
	id := r.PathValue("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		panic(err)
	}
	db.DB.Model(&module).Preload("Lessons").Where("id= ?", idInt).First(&module)
	utils.SendOkResponse(w, module)

}

func UpdateModule(w http.ResponseWriter, r *http.Request) {
	module := models.Module{}
	id := r.PathValue("id")

	err := json.NewDecoder(r.Body).Decode(&module)
	if err != nil {
		utils.SendErrorResponse(w, map[string]any{"msg": "kjhbn"}, http.StatusInternalServerError)

	}
	db.DB.Model(&module).Where("id= ?", id).Updates(&module)
	utils.SendOkResponse(w, module)
}
