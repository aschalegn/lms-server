package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Assigment struct {
	gorm.Model
	Id          int64     `json:"id" gorm:"primaryKey"`
	Uuid        uuid.UUID `json:"uuid" gorm:"type:uuid;"`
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
