package models

import "time"

type Quiz struct {
	Id          int64   `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Media       string  `json:"media"`
	Duration    float64 `json:"duration"`
	// Lesson      Lesson  `json:"lesson"`
	Topic      string    `json:"topic"`
	Body       string    `json:"body"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
}
