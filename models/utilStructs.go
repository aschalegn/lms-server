package models

import "gorm.io/gorm"

type Address struct {
	gorm.Model
	City    *string `json:"city"`
	State   *string `json:"state"`
	Zip     *string `json:"zip"`
	Country *string `json:"country"`
}
