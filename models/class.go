package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Class struct {
	*gorm.Model
	ID        int       `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid      uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Name      string    `json:"name"`
	Tumnail   *string   `json:"tumnail"`
	CoverImg  *string   `json:"coverImg"`
	StartDate time.Time `json:"startDate" gorm:"default:CURRENT_TIMESTAMP" `
	EndDate   time.Time `json:"endDate" gorm:"default:CURRENT_TIMESTAMP"`
}

type ClassStudent struct {
	*gorm.Model
	ID        int       `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid      uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Active    bool      `json:"active" form:"active" gorm:"default:true"`
	ClassId   int       `json:"classId" form:"classId"`
	Class     *Class    `json:"class" form:"class" gorm:"foreignKey: ClassId"`
	StudentId int       `json:"studentId" form:"studentId"`
	Student   *Student  `json:"student" form:"student" gorm:"foreignKey: StudentId"`
}

type ClassCourse struct {
	*gorm.Model
	ID       int       `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid     uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Active   bool      `json:"active" form:"active" gorm:"default:true"`
	ClassId  int       `json:"classId" form:"classId"`
	CourseId int       `json:"courseId" form:"courseId"`
	ForAll   bool      `json:"forAll" gorm:"default:true" `
	Class    *Class    `json:"class" form:"class" gorm:"foreignKey: ClassId"`
	Course   *Course   `json:"course" form:"course" gorm:"foreignKey: CourseId"`
}

type ClassQuiz struct {
	*gorm.Model
	ID      int       `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid    uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Active  bool      `json:"active" form:"active" gorm:"default:true"`
	ClassId int       `json:"classId" form:"classId"`
	Class   *Class    `json:"class" form:"class" gorm:"foreignKey: ClassId"`
	QuizId  int       `json:"quizId" form:"quizId"`
	Quiz    *Quiz     `json:"quiz" form:"quiz" gorm:"foreignKey: QuizId"`
	ForAll  bool      `json:"forAll" gorm:"default:true"`
	Grades  []int     `json:"grades" gorm:"type:integer[]"`
	Avarage int       `json:"avarage"`
}
