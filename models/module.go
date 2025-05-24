package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Module struct {
	gorm.Model
	ID          int64     `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid        uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Name        *string   `json:"name"`
	Description *string   `json:"description"`
	Image       *string   `json:"image"`
	Duration    float64   `json:"duration"`
	Course      int64     `json:"course,string"`
	Difficulty  int       `json:"difficulty"`
	Order       *int      `json:"order"`
	Lessons     []Lesson  `json:"lessons" gorm:"foreignKey:module"`
	Created_at  time.Time `json:"created_at"`
	Updated_at  time.Time `json:"updated_at"`
	IsCompleted bool      `json:"isCompleted"`
}
