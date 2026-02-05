package submission

import (
	"time"

	"github.com/google/uuid"
)

// Submission DTOs

type SubmitAssignmentRequest struct {
	AssignmentID uuid.UUID `json:"assignment_id" binding:"required"`
	Content      string    `json:"content"`
	FileURL      string    `json:"file_url"`
	Files        string    `json:"files"`
}

type UpdateSubmissionRequest struct {
	Content *string `json:"content,omitempty"`
	FileURL *string `json:"file_url,omitempty"`
	Files   *string `json:"files,omitempty"`
}

type GradeSubmissionRequest struct {
	Score    int    `json:"score" binding:"required,min=0"`
	Feedback string `json:"feedback"`
	Status   string `json:"status"`
}

type SubmissionResponse struct {
	ID            uuid.UUID  `json:"id"`
	AssignmentID  uuid.UUID  `json:"assignment_id"`
	LearnerID     uuid.UUID  `json:"learner_id"`
	Content       string     `json:"content"`
	FileURL       string     `json:"file_url"`
	Files         string     `json:"files"`
	Score         *int       `json:"score,omitempty"`
	Feedback      string     `json:"feedback"`
	Status        string     `json:"status"`
	AttemptNumber int        `json:"attempt_number"`
	IsLate        bool       `json:"is_late"`
	SubmittedAt   time.Time  `json:"submitted_at"`
	GradedAt      *time.Time `json:"graded_at,omitempty"`
	GradedBy      *uuid.UUID `json:"graded_by,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type PaginatedSubmissionsResponse struct {
	Submissions []SubmissionResponse `json:"submissions"`
	Total       int64                `json:"total"`
	Page        int                  `json:"page"`
	Limit       int                  `json:"limit"`
	TotalPages  int                  `json:"total_pages"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
