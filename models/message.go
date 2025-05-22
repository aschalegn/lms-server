package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Message struct {
	gorm.Model
	ID         int       `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid       uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	User       *Student  `json:"user"`
	Body       string    `json:"body"`
	Topic      string    `json:"topic"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
}
