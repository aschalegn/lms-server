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
	"time"
)

func AddNewCourse(w http.ResponseWriter, r *http.Request) {
	course := models.Course{}
	err := json.NewDecoder(r.Body).Decode(&course)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	err = db.DB.Create(&course).Error
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	utils.SendOkResponse(w, course)
}

func GetCoursesList(w http.ResponseWriter, r *http.Request) {
	courses := []models.Course{}
	classesCourse := []models.ClassCourse{}
	query := r.URL.Query()
	classId := query.Get("classId")
	from := query.Get("from")
	limit := query.Get("limit")
	fromInt, err := strconv.Atoi(from)
	if err != nil {
		fromInt = 0
	}
	limitInt, err := strconv.Atoi(limit)
	if err != nil {
		limitInt = 20
	}

	if classId != "" {
		classIdInt, err := strconv.Atoi(classId)
		if err == nil {
			err = db.DB.Preload("Course").Where("class_id= ?", classIdInt).Find(&classesCourse).Error
			if err != nil {
				fmt.Println(err.Error())
			}
			for i := 0; i < len(classesCourse); i++ {
				courses = append(courses, *classesCourse[i].Course)
			}
		}
	} else {
		err := db.DB.Preload("Categories").Preload("Instructors").Limit(limitInt).Offset(fromInt).Find(&courses).Error
		if err != nil {
			fmt.Println(err.Error())
			utils.SendErrorResponse(w, map[string]string{"error": "error fetching courses"}, http.StatusInternalServerError)
			return
		}
	}
	utils.SendOkResponse(w, courses)
}

func GetSingleCourse(w http.ResponseWriter, r *http.Request) {
	course := models.Course{}
	id := r.PathValue("id")
	fmt.Println(id)
	// idInt, err := strconv.Atoi(id)
	// if err != nil {
	// 	utils.SendErrorResponse(w, map[string]string{"error": "id is not valid"}, http.StatusBadRequest)
	// 	return
	// }

	err := db.DB.Model(&course).Preload("Categories").Preload("Instructors").Where("id = ?", id).First(&course).Error
	if err != nil {
		log.Printf("error: %v", err)
		utils.SendErrorResponse(w, map[string]string{"error": "record not found"}, http.StatusNotFound)
		return
	}
	utils.SendOkResponse(w, course)
}

func UpdateCourse(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "id is not valid"}, http.StatusBadRequest)
		return
	}

	course := models.Course{}
	err = json.NewDecoder(r.Body).Decode(&course)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	db.DB.Model(&course).Where("id= ?", idInt).Updates(&course)
	utils.SendOkResponse(w, course)
}

func GetFullCourse(w http.ResponseWriter, r *http.Request) {
	course := models.Course{}
	id := r.PathValue("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "id is not valid"}, http.StatusBadRequest)
		return
	}
	log.Println(idInt)

	db.DB.
		Model(&course).
		Preload("Categories").
		Preload("Instructors").
		Preload("Modules.Lessons.Material").
		Where("id = ?", idInt).
		First(&course)
	log.Printf("ID: %v", course.Name)
	log.Printf("ID: %v", course.ID)
	utils.SendOkResponse(w, course)
}

func EnrollToCourse(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	student_id := r.URL.Query().Get("studentId")
	studentIdInt, err := strconv.Atoi(student_id)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "student id is not valid"}, http.StatusBadRequest)
		return
	}

	course_id, err := strconv.Atoi(id)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "course id is not valid"}, http.StatusBadRequest)
		return
	}

	studentCourse := models.StudentCourse{}
	studentCourse.StudentId = studentIdInt
	studentCourse.CourseId = course_id
	studentCourse.Started_at = time.Now()

	err = db.DB.Create(&studentCourse).Error
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, map[string]string{"error": "error enrolling student to course"}, http.StatusBadRequest)
		return
	}

	utils.SendOkResponse(w, map[string]string{"message": "Student enrolled successfully"})
}

func GetMyCourses(w http.ResponseWriter, r *http.Request) {
	student_id := r.URL.Query().Get("userId")
	studentIdInt, _ := strconv.Atoi(student_id)

	coursesStudent := []models.StudentCourse{}
	err := db.DB.Model(coursesStudent).Preload("Course").Where("student_id=?", studentIdInt).Find(&coursesStudent).Error
	if err != nil {
		fmt.Println(err.Error())
		utils.SendErrorResponse(w, map[string]string{"error": "error fetching courses"}, http.StatusInternalServerError)
		return
	}

	utils.SendOkResponse(w, coursesStudent)
}

func GetCoursesByClass(w http.ResponseWriter, r *http.Request) {
	classId, err := strconv.Atoi(r.URL.Query().Get("classId"))
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "class id is not valid"}, http.StatusBadRequest)
		return
	}

	classCourse := []models.ClassCourse{}
	err = db.DB.Model(&classCourse).Preload("Course").Where("class_id=?", classId).Find(&classCourse).Error
	if err != nil {
		fmt.Println(err.Error())
		utils.SendErrorResponse(w, map[string]string{"error": "error fetching courses"}, http.StatusInternalServerError)
		return
	}

	utils.SendOkResponse(w, classCourse)
}

func AddStudentToCourse(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	student_id := r.URL.Query().Get("studentId")

	studentIdInt, err := strconv.Atoi(student_id)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "student id is not valid"}, http.StatusBadRequest)
		return
	}

	course_id, err := strconv.Atoi(id)
	if err != nil {
		utils.SendErrorResponse(w, map[string]string{"error": "course id is not valid"}, http.StatusBadRequest)
		return
	}

	studentCourse := models.StudentCourse{}
	studentCourse.StudentId = studentIdInt
	studentCourse.CourseId = course_id

	err = db.DB.Create(&studentCourse).Error
	if err != nil {
		fmt.Println(err)
		utils.SendErrorResponse(w, map[string]string{"error": "error adding student to course"}, http.StatusBadRequest)
		return
	}

	utils.SendOkResponse(w, map[string]string{"message": "Student added to course successfully"})
}
