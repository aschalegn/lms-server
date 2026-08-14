package models

import (
	"github.com/google/uuid"
)

type Node struct {
	ID        int       `json:"id,string" gorm:"primaryKey;autoIncrement"`
	UUID      uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Title     int       `json:"title"`
	Data      string    `json:"data"`
	MindMapID *int64    `json:"mindMapId,string"`
	ParentID  *int      `json:"parentId,string"`
	Parent    *Node     `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Children  []Node    `json:"children,omitempty" gorm:"foreignKey:ParentID"`
}

type MindMap struct {
	ID          int64     `json:"id,string" gorm:"primaryKey;autoIncrement"`
	UUID        uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Title       string    `json:"name"`
	Nodes       []Node    `json:"owner" gorm:"foreignKey:MindMapID"`
	Description string    `json:"description"`
}
