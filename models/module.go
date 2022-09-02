package models

import (
	"time"
)

type Module struct {
	Id          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Image       string    `json:"image"`
	Duration    float64   `json:"duration"`
	Course      Course    `json:"course"`
	Lessons     []Lesson  `json:"lessons"`
	Created_at  time.Time `json:"created_at"`
	Updated_at  time.Time `json:"updated_at"`
	IsCompleted bool      `json:"isCompleted"`
}

// func (s *module) UnmarshalJSON(b []byte) error {
// 	strId := string(b)
// 	if idInt, err := strconv.Atoi(strId); err == nil {
// 		s.Id = int64(idInt)
// 	}
// 	return nil
// }
