package models

import (
	"time"

	"gorm.io/gorm"
)

type Assigment struct {
	gorm.Model
	Id          int64     `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Image       string    `json:"image"`
	Duration    float64   `json:"duration"`
	Answer      string    `json:"answer"`
	Course      uint      `json:"course"`
	Created_at  time.Time `json:"created_at"`
	Updated_at  time.Time `json:"updated_at"`
	IsCompleted bool      `json:"isCompleted"`
}
