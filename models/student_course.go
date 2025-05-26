package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StudentCourse struct {
	gorm.Model
	ID         int64     `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid       uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	StudentId  int       `json:"studentId" form:"studentId"`
	CourseId   int       `json:"courseId" form:"courseId"`
	IsDone     bool      `json:"isDone" form:"isDone" gorm:"default:false"`
	Progress   int       `json:"progress"`
	Started_at time.Time `json:"started_at"`
	Student    *Student  `json:"student" form:"student" gorm:"foreignKey: StudentId"`
	Course     *Course   `json:"course" form:"course" gorm:"foreignKey: CourseId"`
	Ended_at   time.Time `json:"ended_at"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
	// LastLesson *Lesson   `json:"lastLesson" form:"lastLesson"`
}

type LessonCourse struct {
	gorm.Model
	ID         int64     `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid       uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	IsDone     bool      `json:"isDone" form:"isDone" gorm:"default:false"`
	Progress   int       `json:"progress"`
	Started_at time.Time `json:"started_at"`
	Ended_at   time.Time `json:"ended_at"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`

	// Relationship
	LessonId int64   `json:"lessonId,string" form:"lessonId"`
	CourseId int64   `json:"courseId,string" form:"courseId"`
	Lesson   *Lesson `json:"lesson" form:"lesson" gorm:"foreignKey: LessonId"`
	Course   *Course `json:"course" form:"course" gorm:"foreignKey: CourseId"`
}
