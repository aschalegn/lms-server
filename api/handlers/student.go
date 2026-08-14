package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"teching_platform/api/db"
	"teching_platform/api/utils"
	internals "teching_platform/internal"
	"teching_platform/models"
)

func AddNewStudent(w http.ResponseWriter, r *http.Request) {
	student := models.Student{}
	err := json.NewDecoder(r.Body).Decode(&student)
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, map[string]string{"error": "error decoding student"}, http.StatusBadRequest)
		return
	}

	hash, err := internals.HashPassword(student.Password)
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, map[string]string{"error": "error hashing password"}, http.StatusInternalServerError)
		return
	}
	student.Password = hash
	if student.Type == "" {
		student.Type = models.StudentType
	}

	err = db.DB.Create(&student).Error
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, map[string]string{"error": "error creating student"}, http.StatusInternalServerError)
		return
	}

	token, err := internals.GanerateToken(student.Email)
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, map[string]string{"error": "error generating token"}, http.StatusUnauthorized)
		return
	}

	utils.SendOkResponse(w, map[string]interface{}{"user": student, "token": token})
}

func LogInStudent(w http.ResponseWriter, r *http.Request) {
	type Body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	student := models.Student{}
	body := Body{}
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"message": "Error parsigng the data"}, http.StatusBadRequest)
		return
	}

	err = db.DB.Model(student).Where("email=?", body.Email).First(&student).Error
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"message": "email or password are incorrect"}, http.StatusUnauthorized)
		return
	}

	decrypt, _ := internals.DencryptPassword(student.Password, body.Password)
	if !decrypt {
		utils.SendErrorResponse(w, map[string]string{"error": "email or password are incorrect"}, http.StatusUnauthorized)
		return
	}
	token, err := internals.GanerateToken(student.Email)
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, map[string]string{"error": "error generating token"}, http.StatusInternalServerError)
		return
	}
	utils.SendOkResponse(w, map[string]interface{}{"user": student, "token": token, "role": "student"})
}

func GetStudentsList(w http.ResponseWriter, r *http.Request) {
	students := []models.Student{}
	from := r.URL.Query().Get("from")
	limit := r.URL.Query().Get("limit")
	fromInt, err := strconv.Atoi(from)
	if err != nil {
		fromInt = 0
	}
	limitInt, err := strconv.Atoi(limit)
	if err != nil {
		limitInt = 20
	}

	err = db.DB.Model(&students).Offset(fromInt * limitInt).Limit(limitInt).Find(&students).Error
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, map[string]string{"error": "error fetching students"}, http.StatusInternalServerError)
		return
	}

	utils.SendOkResponse(w, students)
}

func GetSingleStudent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "id is not valid"}, http.StatusBadRequest)
		return
	}

	student := models.Student{}
	classes := []models.ClassStudent{}
	courses := []models.StudentCourse{}

	err = db.DB.Model(&student).Where("id", id).First(&student).Error
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, map[string]string{"error": "id not exists"}, http.StatusNotFound)
		return
	}

	db.DB.Model(&classes).Where("student_id", id).Find(&classes)
	db.DB.Model(&courses).Where("student_id", id).Find(&courses)

	utils.SendOkResponse(w, map[string]interface{}{"student": student, "classes": classes})
}

func UpdateStudent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "id is not valid"}, http.StatusBadRequest)
		return
	}

	student := models.Student{}
	err = json.NewDecoder(r.Body).Decode(&student)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "error decoding student"}, http.StatusBadRequest)
		return
	}

	err = db.DB.Model(&student).Where("id = ?", id).Updates(student).Error
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "error updating student"}, http.StatusInternalServerError)
		return
	}

	utils.SendOkResponse(w, student)
}

func DeleteStudent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "id is not valid"}, http.StatusBadRequest)
		return
	}

	err = db.DB.Delete(&models.Student{}, id).Error
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "error deleting student"}, http.StatusInternalServerError)
		return
	}

	utils.SendOkResponse(w, map[string]string{"message": "Student deleted successfully"})
}
