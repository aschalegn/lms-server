package models

import (
	"encoding/json"
	"time"
)

type Lesson struct {
	Id          int              `json:"id"`
	Title       string           `json:"title"`
	Image       *string          `json:"image"`
	Description *string          `json:"description"`
	Media       *json.RawMessage `json:"media" form:"media"`
	Duration    float64          `json:"duration"`
	LessonType  *string          `json:"type"`
	Module      Module           `json:"module"`
	Category    Category         `json:"category"`
	Order       int              `json:"order"`
	Topic       *string          `json:"topic"`
	Body        *string          `json:"body"`
	Quizes      Quiz             `json:"quizes"`
	Created_at  time.Time        `json:"created_at"`
	Updated_at  time.Time        `json:"updated_at"`
}

// func (l *Lesson) Get() ([]Lesson, error) {
// 	// lessons := Lesson{}
// 	// return [Lesson]
// }
