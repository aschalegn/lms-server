package models

import (
	"encoding/json"
	"time"
)

type Auth interface {
	logIn() (interface{}, string)
}

type Student struct {
	Id         int64            `json:"id"`
	First_name string           `json:"first_name"`
	Last_name  string           `json:"last_name"`
	Email      string           `json:"email"`
	Password   string           `json:"password"`
	Phone      string           `json:"phone"`
	Address    *json.RawMessage `json:"address"`
	Image      *string          `json:"image"`
	Birthday   string           `json:"birthday"`
	Courses    []Course         `json:"courses"`
	Created_at string           `json:"created_at"`
	Updated_at string           `json:"updated_at"`
}

func (s Student) logIn() (interface{}, string) {
	return Student{}, ""
}

type Instructor struct {
	Id         int64           `json:"id"`
	First_name string          `json:"first_name"`
	Last_name  string          `json:"last_name"`
	Email      string          `json:"email"`
	Password   string          `json:"password"`
	Phone      string          `json:"phone"`
	Address    json.RawMessage `json:"address"`
	Image      string          `json:"image"`
	Created_at time.Time       `json:"created_at"`
	Updated_at time.Time       `json:"updated_at"`
	Birthday   string          `json:"birthday"`
	Students   []Student       `json:"students"`
	Courses    []Course        `json:"courses"`
}

func (s Instructor) LogIn() (interface{}, string) {
	return Instructor{}, ""
}
