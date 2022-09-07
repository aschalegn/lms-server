package models

import "time"

type Course struct {
	Id          *int         `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Image       string       `json:"image"`
	Price       float64      `json:"price"`
	Duration    float64      `json:"duration"`
	IntroVideo  *string      `json:"introVideo"`
	Defficulty  *int         `json:"defficulty"`
	Category    Category     `json:"category"`
	Instructors []Instructor `json:"instructor"`
	Students    []Student    `json:"students"`
	Created_at  time.Time    `json:"created_at"`
	Updated_at  time.Time    `json:"updated_at"`
}
