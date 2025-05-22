package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Assigment struct {
	gorm.Model
	ID          int64     `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid        uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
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
