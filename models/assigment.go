package models

import "time"

type Assigment struct {
	Id          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Image       string    `json:"image"`
	Duration    float64   `json:"duration"`
	Answer      string    `json:"answer"`
	Created_at  time.Time `json:"created_at"`
	Updated_at  time.Time `json:"updated_at"`
	IsCompleted bool      `json:"isCompleted"`
}
