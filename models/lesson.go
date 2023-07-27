package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Block struct {
	gorm.Model
	Id    int       `form:"id" json:"id" gorm:"primaryKey"`
	Uuid  uuid.UUID `form:"uuid" json:"uuid" gorm:"type:uuid"`
	Title string    `form:"title" json:"title"`
}

type Lesson struct {
	gorm.Model
	Id          int              `json:"id" gorm:"primaryKey"`
	Uuid        uuid.UUID        `json:"uuid" gorm:"type:uuid;"`
	Title       string           `json:"title"`
	Image       *string          `json:"image"`
	Description *string          `json:"description"`
	MediaId     int              `json:"media_id" form:"media_id"`
	Media       *Media           `json:"media" form:"media" gorm:"foreignKey:MediaId"`
	Duration    float64          `json:"duration"`
	IsCompleted bool             `json:"isCompleted"`
	StartedAt   *time.Time       `json:"startedAt"`
	LessonType  string           `json:"type"`
	Module      uint             `json:"module"`
	Order       int              `json:"order"`
	Topic       *string          `json:"topic"`
	Body        *json.RawMessage `json:"body" gorm:"type:jsonb"`
	Quizes      []Quiz           `json:"quizes" gorm:"many2many:lesson_quizs" `
	Created_at  time.Time        `json:"created_at"`
	Updated_at  time.Time        `json:"updatedAt"`
}
