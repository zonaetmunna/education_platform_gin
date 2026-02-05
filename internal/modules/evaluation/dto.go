package evaluation

import (
	"time"

	"github.com/google/uuid"
)

// Rubric DTOs

type CreateRubricCriteriaRequest struct {
	AssignmentID uuid.UUID `json:"assignment_id" binding:"required"`
	Title        string    `json:"title" binding:"required,min=3,max=255"`
	Description  string    `json:"description"`
	MaxScore     int       `json:"max_score" binding:"required,min=1"`
	Weight       float64   `json:"weight"`
	Position     int       `json:"position"`
}

type UpdateRubricCriteriaRequest struct {
	Title       *string  `json:"title,omitempty" binding:"omitempty,min=3,max=255"`
	Description *string  `json:"description,omitempty"`
	MaxScore    *int     `json:"max_score,omitempty" binding:"omitempty,min=1"`
	Weight      *float64 `json:"weight,omitempty"`
	Position    *int     `json:"position,omitempty"`
}

type RubricCriteriaResponse struct {
	ID           uuid.UUID `json:"id"`
	AssignmentID uuid.UUID `json:"assignment_id"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	MaxScore     int       `json:"max_score"`
	Weight       float64   `json:"weight"`
	Position     int       `json:"position"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Submission Evaluation DTOs

type CreateSubmissionEvaluationRequest struct {
	SubmissionID uuid.UUID `json:"submission_id" binding:"required"`
	CriteriaID   uuid.UUID `json:"criteria_id" binding:"required"`
	Score        int       `json:"score" binding:"required,min=0"`
	Comment      string    `json:"comment"`
}

type UpdateSubmissionEvaluationRequest struct {
	Score   *int    `json:"score,omitempty" binding:"omitempty,min=0"`
	Comment *string `json:"comment,omitempty"`
}

type SubmissionEvaluationResponse struct {
	ID           uuid.UUID `json:"id"`
	SubmissionID uuid.UUID `json:"submission_id"`
	CriteriaID   uuid.UUID `json:"criteria_id"`
	Score        int       `json:"score"`
	Comment      string    `json:"comment"`
	EvaluatedBy  uuid.UUID `json:"evaluated_by"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type DetailedEvaluationResponse struct {
	Criteria    RubricCriteriaResponse       `json:"criteria"`
	Evaluation  SubmissionEvaluationResponse `json:"evaluation"`
	Percentage  float64                      `json:"percentage"`
	MaxPossible int                          `json:"max_possible"`
}

// Peer Review DTOs

type CreatePeerReviewRequest struct {
	SubmissionID uuid.UUID `json:"submission_id" binding:"required"`
	Rating       int       `json:"rating" binding:"required,min=1,max=5"`
	Comment      string    `json:"comment"`
	IsAnonymous  bool      `json:"is_anonymous"`
}

type UpdatePeerReviewRequest struct {
	Rating  *int    `json:"rating,omitempty" binding:"omitempty,min=1,max=5"`
	Comment *string `json:"comment,omitempty"`
}

type PeerReviewResponse struct {
	ID           uuid.UUID  `json:"id"`
	SubmissionID uuid.UUID  `json:"submission_id"`
	ReviewerID   *uuid.UUID `json:"reviewer_id,omitempty"` // Null if anonymous
	Rating       int        `json:"rating"`
	Comment      string     `json:"comment"`
	IsAnonymous  bool       `json:"is_anonymous"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type PeerReviewSummaryResponse struct {
	AverageRating float64              `json:"average_rating"`
	TotalReviews  int                  `json:"total_reviews"`
	Reviews       []PeerReviewResponse `json:"reviews"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
