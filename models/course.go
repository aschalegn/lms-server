package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Course struct {
	gorm.Model
	ID          int64            `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid        uuid.UUID        `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Summary     *string          `json:"summary"`
	Image       *Material        `json:"image" gorm:"-"`
	Price       float64          `json:"price"`
	Duration    float64          `json:"duration"`
	IntroVideo  *string          `json:"introVideo"`
	Defficulty  *int             `json:"defficulty"`
	IsPublic    bool             `json:"isPublic" gorm:"defualt:true"`
	Purpose     string           `json:"purpose"`
	Modules     []*Module        `json:"modules" gorm:"foreignKey:course"`
	Categories  []*Category      `json:"categories" gorm:"many2many:categories_courses"`
	Instructors []*Instructor    `json:"instructor" gorm:"many2many:course_instructors"`
	Students    []*StudentCourse `json:"students" gorm:"many2many:student_courses"`
	Created_at  time.Time        `json:"createdAt"`
	Updated_at  time.Time        `json:"updatedAt"`
	// Assigments  []*Assigment     `json:"assigments" gorm:"foreignKey:CourseID"`
}
