package models

import "time"

type Message struct {
	Id         int       `json:"id"`
	User       *Student  `json:"user"`
	Body       string    `json:"body"`
	Topic      *string   `json:"topic"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
}
