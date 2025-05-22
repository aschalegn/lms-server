package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Category struct {
	gorm.Model
	ID          int64     `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid        uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Title       int       `json:"title"`
	Description int       `json:"description"`
	Courses     []*Course `json:"courses" gorm:"many2many:categories_courses"`
	Tumbnail    int       `json:"tumbnail"`
	Created_at  time.Time `json:"created_at"`
	Updated_at  time.Time `json:"updated_at"`
}
