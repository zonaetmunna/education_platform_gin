package progress

import (
	"time"

	"github.com/google/uuid"
)

// Progress DTOs

type UpdateItemProgressRequest struct {
	IsStarted         *bool    `json:"is_started,omitempty"`
	IsCompleted       *bool    `json:"is_completed,omitempty"`
	CompletionPercent *float64 `json:"completion_percent,omitempty"`
	TimeSpent         *int     `json:"time_spent_seconds,omitempty"`
	Score             *int     `json:"score,omitempty"`
	MaxScore          *int     `json:"max_score,omitempty"`
}

type ItemProgressResponse struct {
	ID                uuid.UUID  `json:"id"`
	CurriculumItemID  uuid.UUID  `json:"curriculum_item_id"`
	LearnerID         uuid.UUID  `json:"learner_id"`
	IsStarted         bool       `json:"is_started"`
	IsCompleted       bool       `json:"is_completed"`
	CompletionPercent float64    `json:"completion_percent"`
	TimeSpent         int        `json:"time_spent_seconds"`
	Score             *int       `json:"score,omitempty"`
	MaxScore          *int       `json:"max_score,omitempty"`
	AttemptCount      int        `json:"attempt_count"`
	LastAccessAt      *time.Time `json:"last_access_at,omitempty"`
	StartedAt         *time.Time `json:"started_at,omitempty"`
	CompletedAt       *time.Time `json:"completed_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type CourseProgressResponse struct {
	ID                uuid.UUID  `json:"id"`
	CourseID          uuid.UUID  `json:"course_id"`
	LearnerID         uuid.UUID  `json:"learner_id"`
	CompletionPercent float64    `json:"completion_percent"`
	TotalItems        int        `json:"total_items"`
	CompletedItems    int        `json:"completed_items"`
	TotalTimeSpent    int        `json:"total_time_spent_seconds"`
	LastAccessAt      *time.Time `json:"last_access_at,omitempty"`
	StartedAt         *time.Time `json:"started_at,omitempty"`
	CompletedAt       *time.Time `json:"completed_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type DetailedCourseProgressResponse struct {
	CourseProgress CourseProgressResponse `json:"course_progress"`
	ItemProgress   []ItemProgressResponse `json:"item_progress"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
