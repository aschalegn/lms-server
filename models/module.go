package models

import (
	"time"
)

type Module struct {
	Id          int       `json:"id"`
	Name        *string   `json:"name"`
	Description *string   `json:"description"`
	Image       *string   `json:"image"`
	Duration    float64   `json:"duration"`
	Course      Course    `json:"course"`
	Difficulty  *int      `json:"difficulty"`
	Order       *int      `json:"order"`
	Lessons     []Lesson  `json:"lessons"`
	Created_at  time.Time `json:"created_at"`
	Updated_at  time.Time `json:"updated_at"`
	IsCompleted bool      `json:"isCompleted"`
}
