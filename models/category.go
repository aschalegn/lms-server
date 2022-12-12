package models

import (
	"time"

	"gorm.io/gorm"
)

type Category struct {
	gorm.Model
	Id          int       `json:"id" gorm:"primaryKey"`
	Title       int       `json:"title"`
	Description int       `json:"description"`
	Courses     []*Course `json:"courses" gorm:"many2many:categories_courses"`
	Tumbnail    int       `json:"tumbnail"`
	Created_at  time.Time `json:"created_at"`
	Updated_at  time.Time `json:"updated_at"`
}
