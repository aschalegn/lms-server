package models

import "gorm.io/gorm"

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
	// Title *string `josn:"title"`
	gorm.Model
	Src  *string `json:"src"`
	Type *Type   `json:"type"`
}
