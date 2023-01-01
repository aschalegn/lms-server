package media

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Media struct {
	gorm.Model
	Id    int       `json:"id" gorm:"primaryKey"`
	Uuid  uuid.UUID `json:"uuid" gorm:"type:uuid"`
	Title string    `json:"title"`
}
