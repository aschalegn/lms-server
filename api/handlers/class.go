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

func CreateClass(w http.ResponseWriter, r *http.Request) {
	class := models.Class{}
	err := json.NewDecoder(r.Body).Decode(&class)

	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	err = db.DB.Create(&class).Error
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "error creating class"}, http.StatusBadRequest)
		return
	}

	utils.SendOkResponse(w, class)
}

// option for filtering
func GetClassList(w http.ResponseWriter, r *http.Request) {
	classes := []models.Class{}

	err := db.DB.Find(&classes).Error
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	utils.SendOkResponse(w, classes)
}

func GetClassStudentsList(w http.ResponseWriter, r *http.Request) {
	student_id := r.PathValue("studentId")
	student, err := strconv.Atoi(student_id)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "student id is not valid"}, http.StatusBadRequest)
		return
	}

	classes := []models.ClassStudent{}
	err = db.DB.Model(&classes).Preload("Class").Where("student_id=?", student).Find(&classes).Error
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	utils.SendOkResponse(w, classes)
}

func GetFullClass(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "id is not valid"}, http.StatusBadRequest)
		return
	}

	class := models.Class{}
	students := []models.ClassStudent{}
	quizes := []models.ClassQuiz{}
	courses := []models.ClassCourse{}
	sessions := []models.Session{}

	err = db.DB.Model(&class).Where("id=?", idInt).First(&class).Error
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "error fetching class"}, http.StatusBadRequest)
		return
	}

	db.DB.Model(&students).Preload("Student").Where("class_id=?", idInt).Find(&students)
	db.DB.Model(&quizes).Where("class_id=?", idInt).Find(&quizes)
	db.DB.Model(&courses).Preload("Course").Where("class_id=?", idInt).Find(&courses)
	db.DB.Where("class_id=?", idInt).Order("scheduled_at desc, id desc").Find(&sessions)

	utils.SendOkResponse(w, map[string]interface{}{
		"class":    class,
		"students": students,
		"quizes":   quizes,
		"courses":  courses,
		"sessions": sessions,
	})
}

func AddStudentToClass(w http.ResponseWriter, r *http.Request) {
	classStudent := models.ClassStudent{}
	err := json.NewDecoder(r.Body).Decode(&classStudent)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "error decoding request"}, http.StatusBadRequest)
		return
	}

	if err = db.DB.Create(&classStudent).Error; err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	utils.SendOkResponse(w, classStudent)
}

func AddQuizToClass(w http.ResponseWriter, r *http.Request) {
	classQuiz := models.ClassQuiz{}
	err := json.NewDecoder(r.Body).Decode(&classQuiz)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "error decoding request"}, http.StatusBadRequest)
		return
	}

	if err = db.DB.Create(&classQuiz).Error; err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	utils.SendOkResponse(w, classQuiz)
}

func AddCourseToClass(w http.ResponseWriter, r *http.Request) {
	classCourse := models.ClassCourse{}
	err := json.NewDecoder(r.Body).Decode(&classCourse)
	if err != nil {
		log.Printf("%v", err)
		utils.SendErrorResponse(w, map[string]string{"error": "error decoding request"}, http.StatusBadRequest)
		return
	}

	if err = db.DB.Create(&classCourse).Error; err != nil {
		log.Printf("%v", err)
		utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	utils.SendOkResponse(w, classCourse)
}

func DeleteClass(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := db.DB.Delete(&models.Class{}, id)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"message": "Erorr Deleting a crass"}, http.StatusInternalServerError)
		return
	}
	utils.SendOkResponse(w, map[string]string{"message": fmt.Sprintf("Class %s Deleted Succsesfully", id)})
}
