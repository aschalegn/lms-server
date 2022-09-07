package models

import "time"

type Instructor struct {
	Id         int64     `json:"id"`
	First_name string    `json:"first_name"`
	Last_name  string    `json:"last_name"`
	Email      string    `json:"email"`
	Password   string    `json:"password"`
	Phone      string    `json:"phone"`
	Address    Address   `json:"address"`
	Image      string    `json:"image"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
	Birthday   string    `json:"birthday"`
	Students   []Student `json:"students"`
	Courses    []Course  `json:"courses"`
}
