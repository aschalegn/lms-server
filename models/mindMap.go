package models

import (
	"github.com/google/uuid"
)

type Node struct {
	ID        int       `json:"id,string"`
	UUID      uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Title     int       `json:"title"`
	Data      string    `json:"data"`
	Parent    *Node     `json:"parent"`
	Cchildren *Node     `json:"children"`
}

type MindMap struct {
	ID          int64     `json:"id,string" gorm:"primaryKey;autoIncrement"`
	UUID        uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Title       string    `json:"name"`
	Nodes       []Node    `json:"owner"`
	Description string    `json:"description"`
}
