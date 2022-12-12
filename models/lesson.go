package models

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

type Lesson struct {
	gorm.Model
	Id          int              `json:"id" gorm:"primaryKey"`
	Title       string           `json:"title"`
	Image       *string          `json:"image"`
	Description *string          `json:"description"`
	Media       *json.RawMessage `json:"media" form:"media"`
	Duration    float64          `json:"duration"`
	IsCompleted bool             `json:"isCompleted"`
	StartedAt   *time.Time       `json:"startedAt"`
	LessonType  *string          `json:"type"`
	Module      uint             `json:"module"`
	// Category    Category         `json:"category"`
	Order      int       `json:"order"`
	Topic      *string   `json:"topic"`
	Body       *string   `json:"body"`
	Quizes     []Quiz    `json:"quizes" gorm:"many2many:lesson_quizs" `
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
}

// func (l *Lesson) Get() ([]Lesson, error) {
// 	// lessons := Lesson{}
// 	// return [Lesson]
// }
