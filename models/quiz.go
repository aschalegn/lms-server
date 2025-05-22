package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type QuetionType string

const (
	Code            QuetionType = "code"
	Option          QuetionType = "options"
	Blank           QuetionType = "text"
	MultipleOptions QuetionType = "multipleOptions"
)

type QOption struct {
	*gorm.Model
	ID        uint     `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Answer    string   `json:"answer"`
	Text      string   `json:"text"`
	IsTrue    bool     `json:"isTrue"`
	Explain   string   `json:"explain"`
	File      Material `json:"file" gorm:"-"`
	QuetionID uint     `json:"quetionID"`
}

type Quetion struct {
	*gorm.Model
	ID       int         `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid     uuid.UUID   `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Title    string      `json:"title"`
	File     Material    `json:"file" gorm:"-"`
	Type     QuetionType `json:"type" gorm:"type:text"`
	IsActive bool        `json:"iaActive"`
	Score    *uint8      `json:"score"`
	Options  []QOption   `json:"options"`
	Comment  *string     `json:"comment"`
	Duration []uint      `json:"duration" gorm:"type:text[]"`
	Quizs    []Quiz      `json:"quizs" gorm:"many2many:quetion_quiz;constraint:OnUpdate:CASCADE;"`
	Answer   []string    `json:"answer" gorm:"type:text[]"`
}

type Quiz struct {
	*gorm.Model
	ID                  int       `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid                uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Title               string    `json:"title"`
	Description         string    `json:"description"`
	Comment             string    `json:"comment"`
	Quetions            []Quetion `json:"quetions" gorm:"many2many:quetion_quiz;constraint:OnUpdate:CASCADE;"`
	IsActive            bool      `json:"iaActive"`
	WithMark            bool      `json:"withMark"`
	Image               *string   `json:"image"`
	Asstimeted_duration []uint8   `json:"duration" gorm:"type:text[]"`
	Topic               *string   `json:"topic"`
	Created_at          time.Time `json:"created_at"`
	Updated_at          time.Time `json:"updated_at"`
}
