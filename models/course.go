package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Course struct {
	gorm.Model
	ID          *int             `json:"id" gorm:"primaryKey"`
	Uuid        uuid.UUID        `json:"uuid" gorm:"type:uuid;"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Summary     *string          `json:"summary"`
	Image       *Material        `json:"image" gorm:"-"`
	Price       float64          `json:"price"`
	Duration    float64          `json:"duration"`
	IntroVideo  *string          `json:"introVideo"`
	Defficulty  *int             `json:"defficulty"`
	Modules     []*Module        `json:"modules" gorm:"foreignKey:course"`
	Assigments  []*Assigment     `json:"assigments" gorm:"foreignKey:course"`
	Categories  []*Category      `json:"categories" gorm:"many2many:categories_courses"`
	Instructors []*Instructor    `json:"instructor" gorm:"many2many:course_instructors"`
	Students    []*StudentCourse `json:"students" gorm:"many2many:student_courses"`
	Created_at  time.Time        `json:"createdAt"`
	Updated_at  time.Time        `json:"updatedAt"`
	IsPublic    bool             `json:"isPublic" gorm:"defualt:true"`
}
