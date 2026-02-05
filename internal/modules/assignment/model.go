package assignment

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AssignmentType string

const (
	TypeFileUpload AssignmentType = "file_upload"
	TypeText       AssignmentType = "text"
	TypeCode       AssignmentType = "code"
	TypeProject    AssignmentType = "project"
)

// Assignment - Course assignment
type Assignment struct {
	ID              uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CourseID        uuid.UUID      `gorm:"type:uuid;not null;index" json:"course_id"`
	SectionID       *uuid.UUID     `gorm:"type:uuid;index" json:"section_id,omitempty"`
	LessonID        *uuid.UUID     `gorm:"type:uuid;index" json:"lesson_id,omitempty"`
	Title           string         `gorm:"size:255;not null" json:"title"`
	Description     string         `gorm:"type:text" json:"description"`
	Instructions    string         `gorm:"type:text" json:"instructions"`
	Type            AssignmentType `gorm:"type:varchar(20);default:'file_upload'" json:"type"`
	MaxScore        int            `gorm:"default:100" json:"max_score"`
	PassingScore    int            `gorm:"default:60" json:"passing_score"`
	DueDate         *time.Time     `json:"due_date,omitempty"`
	AllowLateSubmit bool           `gorm:"default:false" json:"allow_late_submit"`
	LatePenalty     int            `gorm:"default:0" json:"late_penalty_percent"`
	MaxAttempts     int            `gorm:"default:1" json:"max_attempts"`
	TimeLimit       int            `gorm:"default:0" json:"time_limit_minutes"`
	Attachments     string         `gorm:"type:text" json:"attachments"` // JSON array of files
	IsPublished     bool           `gorm:"default:false" json:"is_published"`
	Position        int            `gorm:"default:0" json:"position"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

func (a *Assignment) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}

func (Assignment) TableName() string {
	return "assignments"
}

// AssignmentSubmission - Learner's assignment submission
type AssignmentSubmission struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	AssignmentID uuid.UUID      `gorm:"type:uuid;not null;index" json:"assignment_id"`
	LearnerID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"learner_id"`
	Content      string         `gorm:"type:text" json:"content"`
	FileURL      string         `gorm:"size:500" json:"file_url"`
	Files        string         `gorm:"type:text" json:"files"` // JSON array of files
	Score        *int           `json:"score,omitempty"`
	Feedback     string         `gorm:"type:text" json:"feedback"`
	Status       string         `gorm:"type:varchar(20);default:'submitted'" json:"status"` // submitted, graded, returned
	AttemptNumber int           `gorm:"default:1" json:"attempt_number"`
	IsLate       bool           `gorm:"default:false" json:"is_late"`
	SubmittedAt  time.Time      `json:"submitted_at"`
	GradedAt     *time.Time     `json:"graded_at,omitempty"`
	GradedBy     *uuid.UUID     `gorm:"type:uuid" json:"graded_by,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (s *AssignmentSubmission) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	if s.SubmittedAt.IsZero() {
		s.SubmittedAt = time.Now()
	}
	return nil
}

func (AssignmentSubmission) TableName() string {
	return "assignment_submissions"
}
