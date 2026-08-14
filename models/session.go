package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	SessionModeInClass = "in_class"
	SessionModeHybrid  = "hybrid"
	SessionModeRemote  = "remote"

	SessionScheduled = "scheduled"
	SessionLive      = "live"
	SessionEnded     = "ended"

	PresenceInRoom = "in_room"
	PresenceRemote = "remote"
)

type Session struct {
	gorm.Model
	ID                   int64      `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid                 uuid.UUID  `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	ClassID              int64      `json:"classId,string"`
	Class                *Class     `json:"class,omitempty" gorm:"foreignKey:ClassID"`
	LessonID             *int64     `json:"lessonId,string"`
	Lesson               *Lesson    `json:"lesson,omitempty" gorm:"foreignKey:LessonID"`
	Title                string     `json:"title"`
	Mode                 string     `json:"mode" gorm:"default:in_class"`
	Status               string     `json:"status" gorm:"default:scheduled"`
	CurrentStep          int        `json:"currentStep" gorm:"default:0"`
	ScheduledAt          *time.Time `json:"scheduledAt"`
	StartedAt            *time.Time `json:"startedAt"`
	EndedAt              *time.Time `json:"endedAt"`
	QuizID               *int64     `json:"quizId,string"`
	Quiz                 *Quiz      `json:"quiz,omitempty" gorm:"foreignKey:QuizID"`
	PrepCourseID         *int64     `json:"prepCourseId,string"`
	PrepCourse           *Course    `json:"prepCourse,omitempty" gorm:"foreignKey:PrepCourseID"`
	FollowUpAssignmentID *int64     `json:"followUpAssignmentId,string"`
	FollowUpAssignment   *Assigment `json:"followUpAssignment,omitempty" gorm:"foreignKey:FollowUpAssignmentID"`
	CreatedBy            int64      `json:"createdBy,string"`
	Creator              *Instructor `json:"creator,omitempty" gorm:"foreignKey:CreatedBy"`
}

type SessionParticipant struct {
	gorm.Model
	ID        int64     `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid      uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	SessionID int64     `json:"sessionId,string" gorm:"uniqueIndex:idx_session_participant"`
	Session   *Session  `json:"session,omitempty" gorm:"foreignKey:SessionID"`
	StudentID int64     `json:"studentId,string" gorm:"uniqueIndex:idx_session_participant"`
	Student   *Student  `json:"student,omitempty" gorm:"foreignKey:StudentID"`
	JoinedAt  time.Time `json:"joinedAt"`
	Presence  string    `json:"presence" gorm:"default:in_room"`
}

type SessionAnswer struct {
	gorm.Model
	ID          int64     `json:"id,string" gorm:"primaryKey;autoIncrement"`
	Uuid        uuid.UUID `json:"uuid" gorm:"type:uuid;default:uuid_generate_v4()"`
	SessionID   int64     `json:"sessionId,string" gorm:"uniqueIndex:idx_session_answer"`
	Session     *Session  `json:"session,omitempty" gorm:"foreignKey:SessionID"`
	StudentID   int64     `json:"studentId,string" gorm:"uniqueIndex:idx_session_answer"`
	Student     *Student  `json:"student,omitempty" gorm:"foreignKey:StudentID"`
	QuestionID  int64     `json:"questionId,string" gorm:"uniqueIndex:idx_session_answer"`
	Question    *Quetion  `json:"question,omitempty" gorm:"foreignKey:QuestionID"`
	Answer      string    `json:"answer"`
	IsCorrect   bool      `json:"isCorrect"`
	SubmittedAt time.Time `json:"submittedAt"`
}
