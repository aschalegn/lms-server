package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StudentCourse struct {
	gorm.Model
	ID         *int      `json:"id" gorm:"primaryKey"`
	Uuid       uuid.UUID `json:"uuid" gorm:"type:uuid;"`
	StudentId  int       `json:"studentId" form:"studentId"`
	Student    *Student  `json:"student" form:"student" gorm:"foreignKey: StudentId"`
	CourseId   int       `json:"courseId" form:"courseId"`
	Course     *Course   `json:"course" form:"course" gorm:"foreignKey: CourseId"`
	IsDone     bool      `json:"isDone" form:"isDone" gorm:"default:false"`
	Progress   int       `json:"progress"`
	Started_at time.Time `json:"started_at"`
	Ended_at   time.Time `json:"ended_at"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
}
