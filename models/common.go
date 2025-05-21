package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Address struct {
	gorm.Model
	Uuid    uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	City    *string   `json:"city"`
	State   *string   `json:"state"`
	Zip     *string   `json:"zip"`
	Country *string   `json:"country"`
}
