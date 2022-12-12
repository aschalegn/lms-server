package handlers

// import (
// 	"fmt"
// 	"strconv"
// 	"teching_platform/api/db"
// 	"teching_platform/models"

// 	"github.com/gofiber/fiber/v2"
// )

// func Add_new_course(c *fiber.Ctx) error {
// 	course := models.Course{}
// 	err := c.BodyParser(&course)
// 	if err != nil {
// 		return c.Status(500).SendString(err.Error())
// 	}
// 	newCourse, err := db.DB.Query("INSERT INTO courses (name, description, image, price, duration, difficulty,summary) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id",
// 		course.Name, course.Description, course.Image, course.Price, course.Duration, &course.Defficulty)
// 	if err != nil {
// 		fmt.Println(err)
// 	}
// 	defer newCourse.Close()
// 	newCourse.Scan(&course)
// 	return c.Status(200).JSON(course)
// }

// func GetCoursesList(c *fiber.Ctx) error {
// 	courses := []models.Course{}
// 	var from string
// 	var limit string

// 	if c.Query("from") != "" {
// 		from = c.Query("from")
// 	} else {
// 		from = "0"
// 	}
// 	if c.Query("limit") != "" {
// 		limit = c.Query("limit")
// 	} else {
// 		limit = "20"
// 	}

// 	rows, err := db.DB.Query("SELECT * FROM courses OFFSET CAST($1 AS INTEGER) FETCH FIRST CAST($2 AS INTEGEr) ROWS ONLY", from, limit)
// 	if err != nil {
// 		fmt.Println(err)
// 	}
// 	defer rows.Close()
// 	for rows.Next() {
// 		course := models.Course{}
// 		err := rows.Scan(&course.Id, &course.Name, &course.Description, &course.Image, &course.Price, &course.Duration, &course.Defficulty, &course.Category.Id, &course.Summary)

// 		if err != nil {
// 			fmt.Println(err)
// 			panic(err)
// 		}
// 		courses = append(courses, course)
// 	}
// 	return c.Status(200).JSON(courses)
// }

// func GetSingleCourse(c *fiber.Ctx) error {
// 	id := c.Params("id")
// 	idInt, err := strconv.Atoi(id)
// 	if err != nil {
// 		c.Status(400)
// 	}
// 	course := models.Course{}
// 	row, err := db.DB.Query("SELECT * FROM courses WHERE id=$1", idInt)
// 	if err != nil {
// 		c.Status(400)
// 	}
// 	defer row.Close()
// 	row.Next()
// 	row.Scan(&course.Id, &course.Name, &course.Description, &course.Image, &course.Price, &course.Duration, &course.Defficulty, &course.Category.Id)
// 	return c.Status(200).JSON(course)
// }

// func UpdateCourse(c *fiber.Ctx) error {
// 	id := c.Params("id")
// 	idInt, err := strconv.Atoi(id)
// 	if err != nil {
// 		c.Status(400)
// 	}

// 	course := models.Course{}
// 	err = c.BodyParser(&course)
// 	if err != nil {
// 		return c.Status(500).SendString(err.Error())
// 	}
// 	_, err = db.DB.Query("UPDATE courses SET name=$1, description=$2, image=$3, price=$4, duration=$5, difficulty=$6, category=$7,summary=$8 WHERE id=$9",
// 		&course.Name, &course.Description, &course.Image, &course.Price, &course.Duration, &course.Defficulty, &course.Category.Id, &course.Summary,
// 		idInt)
// 	if err != nil {
// 		fmt.Println(err)
// 	}
// 	return c.Status(200).JSON(course)
// }

// func GetFullCourse(c *fiber.Ctx) error {
// 	type FullCourse struct {
// 		Course     models.Course   `json:"course"`
// 		Modules    []models.Module `json:"modules"`
// 		IsEnrolled bool            `json:"isEnrolled"`
// 	}
// 	fullCourse := FullCourse{}

// 	course := models.Course{}

// 	id := c.Params("id")
// 	role := c.Query("role")
// 	idInt, err := strconv.Atoi(id)
// 	var user_id int
// 	user := c.Locals("user")
// 	if role == "student" {
// 		user_id = int(user.(*models.Student).Id)
// 	} else {
// 		user_id = int(user.(*models.Instructor).Id)
// 	}
// 	if err != nil {
// 		c.Status(400)
// 	}

// 	courseRows, err := db.DB.Query(`SELECT * FROM courses WHERE courses.id = $1`, idInt)
// 	if err != nil {
// 		c.Status(400)
// 	}
// 	defer courseRows.Close()
// 	for courseRows.Next() {
// 		err = courseRows.Scan(&course.Id, &course.Name, &course.Description, &course.Image, &course.Price, &course.Duration, &course.Defficulty, &course.Category.Id, &course.Summary)
// 		if err != nil {
// 			fmt.Println(err)
// 			panic(err)
// 		}
// 	}
// 	fullCourse.Course = course
// 	modulesRows, err := db.DB.Query(`SELECT * FROM modules WHERE course = $1`, idInt)
// 	if err != nil {
// 		panic(err)
// 	}

// 	student_course, err := db.DB.Query(`SELECT EXISTS(select * from student_course WHERE course_id=$1 AND student_id=$2)`, idInt, user_id)
// 	if err != nil {
// 		panic(err)
// 	}
// 	defer student_course.Close()
// 	for student_course.Next() {
// 		student_course.Scan(&fullCourse.IsEnrolled)
// 	}
// 	defer modulesRows.Close()

// 	for modulesRows.Next() {
// 		module := models.Module{}
// 		err = modulesRows.Scan(&module.Id, &module.Course.Id, &module.Name, &module.Description,
// 			&module.Image, &module.Duration, &module.Created_at, &module.Updated_at, &module.Difficulty)
// 		if err != nil {
// 			panic(err)
// 		}
// 		lessonsRows, err := db.DB.Query(`SELECT * FROM lessons WHERE module=$1`, &module.Id)
// 		if err != nil {
// 			panic(err)
// 		}
// 		defer lessonsRows.Close()

// 		for lessonsRows.Next() {
// 			lesson := models.Lesson{}
// 			err = lessonsRows.Scan(&lesson.Id, &lesson.Title, &lesson.Description, &lesson.Media, &lesson.Image, &lesson.Duration,
// 				&lesson.Body, &lesson.Topic, &lesson.LessonType, &lesson.Module.Id, &lesson.Created_at, &lesson.Updated_at, &lesson.IsCompleted, &lesson.StartedAt)
// 			if err != nil {
// 				fmt.Println(err)
// 			}
// 			module.Lessons = append(module.Lessons, lesson)
// 		}
// 		fullCourse.Modules = append(fullCourse.Modules, module)
// 	}
// 	return c.Status(200).JSON(fullCourse)
// }

// func EnrollToCourse(c *fiber.Ctx) error {
// 	id := c.Params("id")
// 	student_id := c.Query("student_id")
// 	studentIdInt, err := strconv.Atoi(student_id)
// 	if err != nil {
// 		return c.SendStatus(400)
// 	}
// 	course_id, err := strconv.Atoi(id)
// 	if err != nil {
// 		return c.SendStatus(400)
// 	}

// 	const query = `INSERT INTO student_course(student_id, course_id) VALUES ($1, $2)`
// 	row, err := db.DB.Query(query, studentIdInt, course_id)
// 	if err != nil {
// 		return c.SendStatus(400)
// 	}
// 	defer row.Close()
// 	return c.SendStatus(200)
// }

// func GetMyCourses(c *fiber.Ctx) error {
// 	userId := c.Query("userId")
// 	userIdInt, _ := strconv.Atoi(userId)
// 	rows, err := db.DB.Query(
// 		`SELECT * FROM student_course
// 			RIGHT JOIN courses
// 				ON  id = student_course.course_id
// 			WHERE student_id=$1
// 		`,
// 		userIdInt)
// 	if err != nil {
// 		panic(err)
// 	}
// 	defer rows.Close()

// 	var courses []models.Course
// 	for rows.Next() {
// 		course := models.Course{}
// 		var course_id int
// 		var student_id int
// 		err = rows.Scan(
// 			&course_id, &student_id,
// 			&course.Id,
// 			&course.Name,
// 			&course.Description,
// 			&course.Image,
// 			&course.Price,
// 			&course.Duration,
// 			&course.Defficulty,
// 			&course.Category.Id,
// 			&course.Summary,
// 		)
// 		if err != nil {
// 			panic(err)
// 		}
// 		courses = append(courses, course)
// 	}
// 	return c.Status(200).JSON(courses)
// }
