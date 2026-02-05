package progress

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CurriculumItemProgress - Tracks learner progress on curriculum items (section/lesson/assignment/quiz)
type CurriculumItemProgress struct {
	ID                uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CurriculumItemID  uuid.UUID      `gorm:"type:uuid;not null;index" json:"curriculum_item_id"`
	LearnerID         uuid.UUID      `gorm:"type:uuid;not null;index" json:"learner_id"`
	IsStarted         bool           `gorm:"default:false" json:"is_started"`
	IsCompleted       bool           `gorm:"default:false" json:"is_completed"`
	CompletionPercent float64        `gorm:"type:decimal(5,2);default:0" json:"completion_percent"`
	TimeSpent         int            `gorm:"default:0" json:"time_spent_seconds"` // Total time spent
	Score             *int           `json:"score,omitempty"`                     // For quizzes/assignments
	MaxScore          *int           `json:"max_score,omitempty"`
	AttemptCount      int            `gorm:"default:0" json:"attempt_count"`
	LastAccessAt      *time.Time     `json:"last_access_at,omitempty"`
	StartedAt         *time.Time     `json:"started_at,omitempty"`
	CompletedAt       *time.Time     `json:"completed_at,omitempty"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}

func (p *CurriculumItemProgress) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (CurriculumItemProgress) TableName() string {
	return "curriculum_item_progress"
}

// CourseProgress - Aggregated course progress for a learner
type CourseProgress struct {
	ID                uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CourseID          uuid.UUID      `gorm:"type:uuid;not null;index" json:"course_id"`
	LearnerID         uuid.UUID      `gorm:"type:uuid;not null;index" json:"learner_id"`
	CompletionPercent float64        `gorm:"type:decimal(5,2);default:0" json:"completion_percent"`
	TotalItems        int            `gorm:"default:0" json:"total_items"`
	CompletedItems    int            `gorm:"default:0" json:"completed_items"`
	TotalTimeSpent    int            `gorm:"default:0" json:"total_time_spent_seconds"`
	LastAccessAt      *time.Time     `json:"last_access_at,omitempty"`
	StartedAt         *time.Time     `json:"started_at,omitempty"`
	CompletedAt       *time.Time     `json:"completed_at,omitempty"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}

func (p *CourseProgress) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (CourseProgress) TableName() string {
	return "course_progress"
}
