package evaluation

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RubricCriteria - Evaluation rubric criteria for assignments
type RubricCriteria struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	AssignmentID uuid.UUID      `gorm:"type:uuid;not null;index" json:"assignment_id"`
	Title        string         `gorm:"size:255;not null" json:"title"`
	Description  string         `gorm:"type:text" json:"description"`
	MaxScore     int            `gorm:"default:10" json:"max_score"`
	Weight       float64        `gorm:"type:decimal(5,2);default:1.00" json:"weight"` // Weight for calculation
	Position     int            `gorm:"default:0" json:"position"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (r *RubricCriteria) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}

func (RubricCriteria) TableName() string {
	return "rubric_criteria"
}

// SubmissionEvaluation - Detailed evaluation of submission based on rubric
type SubmissionEvaluation struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	SubmissionID uuid.UUID      `gorm:"type:uuid;not null;index" json:"submission_id"`
	CriteriaID   uuid.UUID      `gorm:"type:uuid;not null;index" json:"criteria_id"`
	Score        int            `gorm:"default:0" json:"score"`
	Comment      string         `gorm:"type:text" json:"comment"`
	EvaluatedBy  uuid.UUID      `gorm:"type:uuid" json:"evaluated_by"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (e *SubmissionEvaluation) BeforeCreate(tx *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	return nil
}

func (SubmissionEvaluation) TableName() string {
	return "submission_evaluations"
}

// PeerReview - Peer review for assignments
type PeerReview struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	SubmissionID uuid.UUID      `gorm:"type:uuid;not null;index" json:"submission_id"`
	ReviewerID   uuid.UUID      `gorm:"type:uuid;not null;index" json:"reviewer_id"`
	Rating       int            `gorm:"default:0" json:"rating"` // 1-5 stars
	Comment      string         `gorm:"type:text" json:"comment"`
	IsAnonymous  bool           `gorm:"default:true" json:"is_anonymous"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (p *PeerReview) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (PeerReview) TableName() string {
	return "peer_reviews"
}
