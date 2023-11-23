package handlers

import (
	"strconv"
	"teching_platform/api/db"
	"teching_platform/models"

	"github.com/gofiber/fiber/v2"
)

func CreateClass(c *fiber.Ctx) error {
	class := models.Class{}
	err := c.BodyParser(&class)

	if err != nil {
		// fmt.Println(err)
		return c.Status(400).JSON(err.Error())
	}
	err = db.GormDB.Create(&class).Error
	if err != nil {
		// fmt.Println(err)
		return c.SendStatus(400)
	}
	return c.Status(201).JSON(class)
}

// option for filtering
func GetClassList(c *fiber.Ctx) error {
	classes := []models.Class{}

	err := db.GormDB.Find(&classes).Error
	if err != nil {
		return c.JSON(err.Error())
	}
	return c.JSON(classes)
}

func GetClassStudentsList(c *fiber.Ctx) error {
	student, err := strconv.Atoi(c.Params("studentId"))
	classes := []models.ClassStudent{}
	err = db.GormDB.Model(&classes).Preload("Class").Where("student_id=?", student).Find(&classes).Error
	if err != nil {
		return c.JSON(err.Error())
	}
	return c.JSON(classes)
}

func GetFullClass(c *fiber.Ctx) error {
	class := models.Class{}
	students := []models.ClassStudent{}
	quizes := []models.ClassQuiz{}
	courses := []models.ClassCourse{}
	idInt, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON("error")
	}
	err = db.GormDB.Model(&class).Where("id=?", idInt).First(&class).Error
	db.GormDB.Model(&students).Preload("Student").Where("class_id=?", idInt).Find(&students)
	db.GormDB.Model(&quizes).Where("class_id=?", idInt).Find(&quizes)
	db.GormDB.Model(&courses).Preload("Course").Where("class_id=?", idInt).Find(&courses)
	//å
	if err != nil {
		return c.Status(400).JSON("error")
	}
	return c.Status(200).JSON(fiber.Map{"class": class, "students": students, "quizes": quizes, "courses": courses})
}

func AddStudentToClass(c *fiber.Ctx) error {
	classStudent := models.ClassStudent{}
	err := c.BodyParser(&classStudent)
	if err != nil {
		return c.SendStatus(400)
	}
	if err = db.GormDB.Create(&classStudent).Error; err != nil {
		return c.Status(400).JSON(err.Error())
	}
	return c.Status(200).JSON(classStudent)
}

func AddQuizToClass(c *fiber.Ctx) error {
	classQuiz := models.ClassQuiz{}
	err := c.BodyParser(&classQuiz)
	if err != nil {
		return c.SendStatus(400)
	}
	if err = db.GormDB.Create(&classQuiz).Error; err != nil {
		return c.Status(400).JSON(err.Error())
	}
	return c.Status(200).JSON(classQuiz)
}

func AddCourseToClass(c *fiber.Ctx) error {
	classCourse := models.ClassCourse{}
	err := c.BodyParser(&classCourse)
	if err != nil {
		return c.SendStatus(400)
	}
	if err = db.GormDB.Create(&classCourse).Error; err != nil {
		return c.Status(400).JSON(err.Error())
	}
	return c.Status(200).JSON(classCourse)
}
