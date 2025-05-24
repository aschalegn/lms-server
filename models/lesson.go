package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Block struct {
	gorm.Model
	ID    int       `form:"id" json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid  uuid.UUID `form:"uuid" json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Title string    `form:"title" json:"title"`
}

type Lesson struct {
	gorm.Model
	ID          int64            `json:"id,string" gorm:"primaryKey;autoIncrement:true;unique"`
	Uuid        uuid.UUID        `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Title       string           `json:"title"`
	Image       *string          `json:"image"`
	Description *string          `json:"description"`
	MaterialId  *int64           `json:"materialId,string" form:"materialId"`
	Material    *Material        `json:"material" form:"material" gorm:"foreignKey:MaterialId"`
	Duration    float64          `json:"duration"`
	IsCompleted bool             `json:"isCompleted"`
	StartedAt   *time.Time       `json:"startedAt"`
	LessonType  string           `json:"type"`
	Module      int64            `json:"module,string"`
	Order       int              `json:"order"`
	Topic       *string          `json:"topic"`
	Body        *json.RawMessage `json:"body" gorm:"type:jsonb"`
	Quizes      []Quiz           `json:"quizes" gorm:"many2many:lesson_quizs" `
	Created_at  time.Time        `json:"created_at"`
	Updated_at  time.Time        `json:"updatedAt"`
}
