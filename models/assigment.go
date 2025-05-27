package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Assigment struct {
	gorm.Model
	ID          int64     `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid        uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Image       string    `json:"image"`
	Duration    float64   `json:"duration"`
	Answer      string    `json:"answer"`
	Created_at  time.Time `json:"created_at"`
	Updated_at  time.Time `json:"updated_at"`
	IsActive    bool      `json:"isActive"`
	DueDate     time.Time `json:"dueDate"`
	MaxPoints   int       `json:"maxPoints"`

	// Relation
	CourseID       int64      `json:"courseId,string"`
	ModuleID       int64      `json:"moduleId,string"`
	OwnerID        int64      `json:"ownerId,string"`
	OrganizationID int64      `json:"organizationId,string"`
	Course         Course     `json:"course" gorm:"foreignKey:CourseID"`
	Module         Module     `json:"module" gorm:"foreignKey:ModuleID"`
	Owner          Instructor `json:"owner" gorm:"foreignKey:OwnerID"`
}
