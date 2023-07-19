package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Module struct {
	gorm.Model
	Id          int       `json:"id" gorm:"primaryKey"`
	Uuid        uuid.UUID `json:"uuid" gorm:"type:uuid"`
	Name        *string   `json:"name"`
	Description *string   `json:"description"`
	Image       *string   `json:"image"`
	Duration    float64   `json:"duration"`
	Course      uint      `json:"course"`
	Difficulty  int       `json:"difficulty"`
	Order       *int      `json:"order"`
	Lessons     []Lesson  `json:"lessons" gorm:"many2many:lesson_quizs"`
	Created_at  time.Time `json:"created_at"`
	Updated_at  time.Time `json:"updated_at"`
	IsCompleted bool      `json:"isCompleted"`
}
