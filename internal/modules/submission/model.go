package submission

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AssignmentSubmission - Learner's assignment submission
type AssignmentSubmission struct {
	ID            uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	AssignmentID  uuid.UUID      `gorm:"type:uuid;not null;index" json:"assignment_id"`
	LearnerID     uuid.UUID      `gorm:"type:uuid;not null;index" json:"learner_id"`
	Content       string         `gorm:"type:text" json:"content"`
	FileURL       string         `gorm:"size:500" json:"file_url"`
	Files         string         `gorm:"type:text" json:"files"` // JSON array of files
	Score         *int           `json:"score,omitempty"`
	Feedback      string         `gorm:"type:text" json:"feedback"`
	Status        string         `gorm:"type:varchar(20);default:'submitted'" json:"status"` // submitted, graded, returned
	AttemptNumber int            `gorm:"default:1" json:"attempt_number"`
	IsLate        bool           `gorm:"default:false" json:"is_late"`
	SubmittedAt   time.Time      `json:"submitted_at"`
	GradedAt      *time.Time     `json:"graded_at,omitempty"`
	GradedBy      *uuid.UUID     `gorm:"type:uuid" json:"graded_by,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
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
