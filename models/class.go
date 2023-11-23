package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Class struct {
	*gorm.Model
	ID        int       `json:"id" gorm:"primaryKey"`
	Uuid      uuid.UUID `json:"uuid" gorm:"type:uuid;gen_random_uuid()"`
	Name      string    `json:"name"`
	Tumnail   *string   `json:"tumnail"`
	CoverImg  *string   `json:"coverImg"`
	StartDate time.Time `json:"startDate" gorm:"default:CURRENT_TIMESTAMP" `
	EndDate   time.Time `json:"endDate" gorm:"default:CURRENT_TIMESTAMP"`
}

type ClassStudent struct {
	*gorm.Model
	ID        int       `json:"id" gorm:"primaryKey"`
	Uuid      uuid.UUID `json:"uuid" gorm:"type:uuid;gen_random_uuid()"`
	Active    bool      `json:"active" form:"active" gorm:"default:true"`
	ClassId   int       `json:"classId" form:"classId"`
	Class     *Class    `json:"class" form:"class" gorm:"foreignKey: ClassId"`
	StudentId int       `json:"studentId" form:"studentId"`
	Student   *Student  `json:"student" form:"student" gorm:"foreignKey: StudentId"`
}

type ClassCourse struct {
	*gorm.Model
	ID       int       `json:"id" gorm:"primaryKey"`
	Uuid     uuid.UUID `json:"uuid" gorm:"type:uuid;gen_random_uuid()"`
	Active   bool      `json:"active" form:"active" gorm:"default:true"`
	ClassId  int       `json:"classId" form:"classId"`
	Class    *Class    `json:"class" form:"class" gorm:"foreignKey: ClassId"`
	CourseId int       `json:"courseId" form:"courseId"`
	Course   *Course   `json:"course" form:"course" gorm:"foreignKey: CourseId"`
	ForAll   bool      `json:"forAll" gorm:"default:true" `
}

type ClassQuiz struct {
	*gorm.Model
	ID      int       `json:"id" gorm:"primaryKey"`
	Uuid    uuid.UUID `json:"uuid" gorm:"type:uuid;gen_random_uuid()"`
	Active  bool      `json:"active" form:"active" gorm:"default:true"`
	ClassId int       `json:"classId" form:"classId"`
	Class   *Class    `json:"class" form:"class" gorm:"foreignKey: ClassId"`
	QuizId  int       `json:"quizId" form:"quizId"`
	Quiz    *Quiz     `json:"quiz" form:"quiz" gorm:"foreignKey: QuizId"`
	ForAll  bool      `json:"forAll" gorm:"default:true"`
	Grades  []int     `json:"grades" gorm:"type:integer[]"`
	Avarage int       `json:"avarage"`
}
