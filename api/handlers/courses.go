package handlers

import (
	"fmt"
	"strconv"
	"teching_platform/api/db"
	"teching_platform/models"

	"github.com/gofiber/fiber/v2"
)

func Add_new_course(c *fiber.Ctx) error {
	course := models.Course{}
	err := c.BodyParser(&course)
	if err != nil {
		return c.Status(400).SendString(err.Error())
	}
	err = db.GormDB.Model(course).Create(&course).Error
	if err != nil {
		return c.Status(400).SendString(err.Error())
	}
	return c.Status(200).JSON(course)
}

func GetCoursesList(c *fiber.Ctx) error {
	courses := []models.Course{}
	var from = 0
	var limit = 20

	if c.Query("from") != "" {
		intFrom, err := strconv.Atoi(c.Query("from"))
		if err != nil {
			from = 0
		}
		from = intFrom
	}
	if c.Query("limit") != "" {
		limitInt, err := strconv.Atoi(c.Query("limit"))
		if err != nil {
			from = 0
		}
		limit = limitInt
	}
	err := db.GormDB.Model(courses).Preload("Categories").Preload("Instructors").Limit(limit).Offset(from).Find(&courses).Error
	if err != nil {
		fmt.Println(err.Error())
	}
	return c.Status(200).JSON(courses)
}

func GetSingleCourse(c *fiber.Ctx) error {
	course := models.Course{}
	id := c.Params("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		c.Status(400)
	}
	db.GormDB.Model(&course).Preload("Categories").Preload("Instructors").Where("id = ?", idInt).First(&course)
	return c.Status(200).JSON(course)
}

func UpdateCourse(c *fiber.Ctx) error {
	id := c.Params("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		c.Status(400)
	}

	course := models.Course{}
	err = c.BodyParser(&course)
	if err != nil {
		return c.Status(500).SendString(err.Error())
	}

	db.GormDB.Model(&course).Where("id= ?", idInt).Updates(&course)

	return c.Status(200).JSON(course)
}

func GetFullCourse(c *fiber.Ctx) error {
	course := models.Course{}

	id := c.Params("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		c.Status(400)
	}
	db.GormDB.Model(&course).Preload("Categories").Preload("Modules").Preload("Instructors").Where("id = ?", idInt).First(&course)
	return c.Status(200).JSON(course)
}

func EnrollToCourse(c *fiber.Ctx) error {
	id := c.Params("id")
	student_id := c.Query("studentId")
	studentIdInt, err := strconv.Atoi(student_id)
	studentCourse := models.StudentCourse{}
	if err != nil {
		return c.SendStatus(400)
	}
	course_id, err := strconv.Atoi(id)
	if err != nil {
		return c.SendStatus(400)
	}

	// const query = `INSERT INTO student_course(student_id, course_id) VALUES ($1, $2) Returns *`
	// row, err := db.DB.Query(query, studentIdInt, course_id)
	studentCourse.StudentId = studentIdInt
	studentCourse.CourseId = course_id
	// fmt.Println(studentCourse.CourseId)
	// fmt.Println(studentCourse.StudentId)
	err = db.GormDB.Model(&studentCourse).Create(&studentCourse).Error
	if err != nil {
		fmt.Println(err)
		return c.SendStatus(400)
	}
	// defer row.Close()
	return c.SendStatus(201)
}

func GetMyCourses(c *fiber.Ctx) error {
	student_id := c.Query("userId")
	coursesStudent := []models.StudentCourse{}
	studentIdInt, _ := strconv.Atoi(student_id)
	// fmt.Println(studentIdInt)
	// .Group("courses.id")
	fmt.Printf("student_id %s", student_id)
	// err := db.GormDB.Model(courses).Joins("JOIN student_course ON student_course.student_id=students.id").Joins("JOIN courses ON courses.id=student_course.course_id").Where("student_course.student_id=?", studentIdInt).Preload("Courses").Find(&courses).Error
	err := db.GormDB.Model(coursesStudent).Preload("Course").Where("student_id=?", studentIdInt).Find(&coursesStudent).Error
	if err != nil {
		fmt.Println(err.Error())
	}
	return c.Status(200).JSON(coursesStudent)
}
