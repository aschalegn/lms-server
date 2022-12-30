package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Type string

const (
	video Type = "video"
	Text  Type = "text"
	Audio Type = "audio"
	Book  Type = "book"
	PDF   Type = "pdf"
	Link  Type = "link"
	code  Type = "code"
)

type Media struct {
	gorm.Model
	Title *string   `josn:"title"`
	Uuid  uuid.UUID `json:"uuid" gorm:"type:uuid"`
	Src   string    `json:"src"`
	Type  *Type     `json:"type"`
}
