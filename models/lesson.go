package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Block struct {
	gorm.Model
	Id    int       `json:"id" gorm:"primaryKey"`
	Uuid  uuid.UUID `json:"uuid" gorm:"type:uuid"`
	Title string    `json:"title"`
}

type Lesson struct {
	gorm.Model
	Id          int              `json:"id" gorm:"primaryKey"`
	Uuid        uuid.UUID        `json:"uuid" gorm:"type:uuid;"`
	Title       string           `json:"title"`
	Image       *string          `json:"image"`
	Description *string          `json:"description"`
	Media       *json.RawMessage `json:"media" form:"media"`
	Duration    float64          `json:"duration"`
	IsCompleted bool             `json:"isCompleted"`
	StartedAt   *time.Time       `json:"startedAt"`
	LessonType  *string          `json:"type"`
	Module      uint             `json:"module"`
	Order       int              `json:"order"`
	Topic       *string          `json:"topic"`
	Body        *string          `json:"body"`
	Quizes      []Quiz           `json:"quizes" gorm:"many2many:lesson_quizs" `
	Created_at  time.Time        `json:"created_at"`
	Updated_at  time.Time        `json:"updated_at"`
}
