package models

import "time"

type Category struct {
	Id          int       `json:"id"`
	Title       int       `json:"title"`
	Description int       `json:"description"`
	Tumbnail    int       `json:"tumbnail"`
	Created_at  time.Time `json:"created_at"`
	Updated_at  time.Time `json:"updated_at"`
}
