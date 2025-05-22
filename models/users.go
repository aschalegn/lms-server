package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type USERTYPE string

const (
	StudentType      USERTYPE = "student"
	InstructorType   USERTYPE = "instructor"
	OrganizationType USERTYPE = "organization"
)

type User interface {
	logIn() (interface{}, string)
}

type Student struct {
	gorm.Model
	ID             int64            `json:"id,string" gorm:"primaryKey;autoIncrement:true;unique"`
	Uuid           uuid.UUID        `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Type           USERTYPE         `json:"type"`
	FirstName      string           `json:"firstName"`
	LastName       string           `json:"lastName"`
	Email          string           `json:"email" gorm:"UNIQUE" `
	Password       string           `json:"password"`
	Phone          string           `json:"phone"`
	Address        *json.RawMessage `json:"address" gorm:"type:jsonb"`
	Image          *string          `json:"image" gorm:"-"`
	Birthday       string           `json:"birthday"`
	Courses        []StudentCourse  `json:"courses" gorm:"many2many:student_courses" `
	Instructors    []Instructor     `json:"instructor" gorm:"many2many:instructors_students"`
	Created_at     string           `json:"created_at"`
	Updated_at     string           `json:"updated_at"`
	OrganizationID *int             `json:"OrganizationID"`
	Organization   *Organization    `json:"otganization"`
}

// gorm:"many2many:student_courses"
type Instructor struct {
	gorm.Model
	ID           int64            `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid         uuid.UUID        `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Type         USERTYPE         `json:"type"`
	FirstName    string           `json:"firstName"`
	LastName     string           `json:"lastName"`
	Email        string           `json:"email" gorm:"UNIQUE"`
	Password     string           `json:"password"`
	Phone        string           `json:"phone"`
	Address      *json.RawMessage `json:"address" gorm:"type:jsonb"`
	Image        *string          `json:"image" gorm:"-"`
	Created_at   time.Time        `json:"created_at"`
	Updated_at   time.Time        `json:"updated_at"`
	Birthday     string           `json:"birthday"`
	Students     []*Student       `json:"students" gorm:"many2many:instructors_students"`
	Courses      []*Course        `json:"courses" gorm:"many2many:course_instructors"`
	Organization []*Organization  `json:"organization" gorm:"many2many:instructors_organizations"`
}

type Organization struct {
	gorm.Model
	ID           int64          `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid         uuid.UUID      `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	Type         USERTYPE       `json:"type"`
	Name         string         `json:"name"`
	Logo         string         `json:"logo"`
	About        string         `json:"about"`
	ConactPhones pq.StringArray `json:"conactPhones" gorm:"type:text[]"`
}
