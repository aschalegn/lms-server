package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MaterialOwner struct {
	Instructor Instructor
	Student    Student
}

type Type string

const (
	video Type = "video"
	Text  Type = "text"
	Audio Type = "audio"
	Book  Type = "book"
	PDF   Type = "pdf"
	Link  Type = "link"
	code  Type = "code"
	quiz  Type = "quiz"
)

type Material struct {
	gorm.Model
	ID             int           `form:"id" json:"id,string" gorm:"primaryKey;autoIncrement"`
	Title          string        `form:"title" json:"title"`
	Uuid           uuid.UUID     `form:"uuid" json:"uuid" gorm:"default:uuid_generate_v4()"`
	Src            string        `form:"file" json:"src"`
	Type           Type          `form:"type" json:"type"`
	OwnerId        int           `form:"owner" json:"ownerId"`
	Owner          *Instructor   `form:"owner" json:"owner" gorm:"foreignKey:OwnerId"`
	OrganizationId *int          `form:"owner" json:"organizationId"`
	Organization   *Organization `form:"organization" json:"organization"  gorm:"foreignKey: OrganizationId"`
}
