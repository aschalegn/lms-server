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
	ID             int64         `json:"id,string" gorm:"primaryKey;autoIncrement" form:"id" `
	Title          string        `json:"title" form:"title" `
	Uuid           uuid.UUID     `json:"uuid" gorm:"default:uuid_generate_v4()" form:"uuid" `
	Src            string        `json:"src" form:"file"`
	Type           Type          `json:"type" form:"type"`
	OwnerId        int64         `json:"ownerId,string" form:"owner"`
	OrganizationId *int64        `json:"organizationId,,string"`
	Owner          Instructor    `form:"owner" json:"owner" gorm:"foreignKey:OwnerId"`
	Organization   *Organization `form:"organization" json:"organization"  gorm:"foreignKey: OrganizationId"`
}
