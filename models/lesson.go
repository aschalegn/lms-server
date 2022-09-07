package models

import "time"

type Lesson struct {
	Id          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Media       string    `json:"media"`
	Duration    float64   `json:"duration"`
	LessonType  Media     `json:"type"`
	Module      Module    `json:"nodule"`
	Category    Category  `json:"category"`
	Order       int       `json:"order"`
	Topic       string    `json:"topic"`
	Body        string    `json:"body"`
	Quizes      Quiz      `json:"quizes"`
	Created_at  time.Time `json:"created_at"`
	Updated_at  time.Time `json:"updated_at"`
}
