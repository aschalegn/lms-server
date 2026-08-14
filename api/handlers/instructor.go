package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"teching_platform/api/db"
	"teching_platform/api/utils"
	internals "teching_platform/internal"
	"teching_platform/models"
)

func AddNewInstructor(w http.ResponseWriter, r *http.Request) {
	instructor := models.Instructor{}
	err := json.NewDecoder(r.Body).Decode(&instructor)
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, map[string]string{"error": "error decoding instructor"}, http.StatusBadRequest)
		return
	}
	if instructor.Password == "" || instructor.Email == "" {
		utils.SendErrorResponse(w, map[string]string{"error": "email and password are required"}, http.StatusBadRequest)
		return
	}
	hash, err := internals.HashPassword(instructor.Password)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "error hashing password"}, http.StatusInternalServerError)
		return
	}
	instructor.Password = hash
	if instructor.Type == "" {
		instructor.Type = models.InstructorType
	}
	err = db.DB.Create(&instructor).Error
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, map[string]string{"error": "error creating instructor"}, http.StatusInternalServerError)
		return
	}
	token, err := internals.GanerateToken(instructor.Email)
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, map[string]string{"error": "error generating token"}, http.StatusUnauthorized)
		return
	}

	utils.SendOkResponse(w, map[string]interface{}{"user": instructor, "token": token})
}

func LogInInstructor(w http.ResponseWriter, r *http.Request) {

	type Body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	instructor := models.Instructor{}
	body := Body{}
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "email or password are incorrect"}, http.StatusBadRequest)
		return
	}

	email := strings.TrimSpace(body.Email)
	password := strings.TrimSpace(body.Password)
	if email == "" || password == "" {
		utils.SendErrorResponse(w, map[string]string{"error": "email or password are incorrect"}, http.StatusUnauthorized)
		return
	}

	err = db.DB.Model(instructor).Where("LOWER(email) = LOWER(?)", email).First(&instructor).Error
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "email or password are incorrect"}, http.StatusUnauthorized)
		return
	}

	stored := strings.TrimSpace(instructor.Password)
	plainMatch := stored == password
	hashedMatch := internals.CheckPassword(stored, password)
	if !plainMatch && !hashedMatch {
		utils.SendErrorResponse(w, map[string]string{"error": "email or password are incorrect"}, http.StatusUnauthorized)
		return
	}
	token, err := internals.GanerateToken(instructor.Email)
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, map[string]string{"error": "error generating token"}, http.StatusInternalServerError)
		return
	}
	utils.SendOkResponse(w, map[string]interface{}{"token": token, "user": instructor, "role": "instructor"})
}

func GetInstructorsList(w http.ResponseWriter, r *http.Request) {
	log.Println(" dhjsbnak")
	instructors := []models.Instructor{}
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
	err = db.DB.Model(&instructors).Find(&instructors).Offset(fromInt).Limit(limitInt).Error
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "error fetching instructors"}, http.StatusInternalServerError)
	}
	utils.SendOkResponse(w, instructors)
}

func GetSingleInstructor(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	instructor := models.Instructor{}
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "id is not valid"}, http.StatusBadRequest)
	}
	row, err := db.DB.Raw("SELECT * FROM instructors WHERE id=$1", id).Scan(&instructor).Rows()
	if err != nil {
		log.Println("shmdvcjsh sjvbljdsf ljsbved")
		utils.SendErrorResponse(w, map[string]string{"error": "id not exists"}, http.StatusNotFound)
	}
	defer row.Close()
	row.Scan(&instructor)
	utils.SendOkResponse(w, instructor)
}

func UpdateInstructor(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "id is not valid"}, http.StatusBadRequest)
	}
	instructor := models.Instructor{}
	err = json.NewDecoder(r.Body).Decode(&instructor)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "id is not valid"}, http.StatusBadRequest)
		return
	}
	if instructor.Password != "" && !internals.IsBcryptHash(instructor.Password) {
		hash, hashErr := internals.HashPassword(instructor.Password)
		if hashErr != nil {
			utils.SendErrorResponse(w, map[string]string{"error": "error hashing password"}, http.StatusInternalServerError)
			return
		}
		instructor.Password = hash
	}
	row, err := db.DB.Raw("UPDATE instructors SET first_name=$1, last_name=$2, email=$3, phone=$4, address=$5, password=$6 WHERE id=$7 RETURNING id", instructor.FirstName, instructor.LastName, instructor.Email, instructor.Phone, instructor.Address, instructor.Password, id).Scan(&instructor).Rows()
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "id is not valid"}, http.StatusBadRequest)
	}
	defer row.Close()
	row.Scan(&instructor)
	utils.SendOkResponse(w, instructor)
}
