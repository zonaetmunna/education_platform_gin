package assignment

import (
	"time"

	"github.com/google/uuid"
)

// Request DTOs

type CreateAssignmentRequest struct {
	CourseID        string     `json:"course_id" binding:"required,uuid"`
	SectionID       string     `json:"section_id" binding:"omitempty,uuid"`
	LessonID        string     `json:"lesson_id" binding:"omitempty,uuid"`
	Title           string     `json:"title" binding:"required,min=2,max=255"`
	Description     string     `json:"description" binding:"omitempty"`
	Instructions    string     `json:"instructions" binding:"omitempty"`
	Type            string     `json:"type" binding:"omitempty,oneof=file_upload text code project"`
	MaxScore        int        `json:"max_score" binding:"omitempty,min=1"`
	PassingScore    int        `json:"passing_score" binding:"omitempty,min=0"`
	DueDate         *time.Time `json:"due_date" binding:"omitempty"`
	AllowLateSubmit bool       `json:"allow_late_submit" binding:"omitempty"`
	LatePenalty     int        `json:"late_penalty_percent" binding:"omitempty,min=0,max=100"`
	MaxAttempts     int        `json:"max_attempts" binding:"omitempty,min=1"`
	TimeLimit       int        `json:"time_limit_minutes" binding:"omitempty,min=0"`
	Attachments     []FileInfo `json:"attachments" binding:"omitempty,dive"`
}

type UpdateAssignmentRequest struct {
	Title           string     `json:"title" binding:"omitempty,min=2,max=255"`
	Description     string     `json:"description" binding:"omitempty"`
	Instructions    string     `json:"instructions" binding:"omitempty"`
	Type            string     `json:"type" binding:"omitempty,oneof=file_upload text code project"`
	MaxScore        *int       `json:"max_score" binding:"omitempty,min=1"`
	PassingScore    *int       `json:"passing_score" binding:"omitempty,min=0"`
	DueDate         *time.Time `json:"due_date" binding:"omitempty"`
	AllowLateSubmit *bool      `json:"allow_late_submit" binding:"omitempty"`
	LatePenalty     *int       `json:"late_penalty_percent" binding:"omitempty,min=0,max=100"`
	MaxAttempts     *int       `json:"max_attempts" binding:"omitempty,min=1"`
	TimeLimit       *int       `json:"time_limit_minutes" binding:"omitempty,min=0"`
	Attachments     []FileInfo `json:"attachments" binding:"omitempty,dive"`
	IsPublished     *bool      `json:"is_published" binding:"omitempty"`
}

type SubmitAssignmentRequest struct {
	Content string     `json:"content" binding:"omitempty"`
	FileURL string     `json:"file_url" binding:"omitempty,url"`
	Files   []FileInfo `json:"files" binding:"omitempty,dive"`
}

type GradeSubmissionRequest struct {
	Score    int    `json:"score" binding:"required,min=0"`
	Feedback string `json:"feedback" binding:"omitempty"`
}

type FileInfo struct {
	Name string `json:"name" binding:"required"`
	URL  string `json:"url" binding:"required,url"`
	Size int64  `json:"size" binding:"omitempty"`
	Type string `json:"type" binding:"omitempty"`
}

// Response DTOs

type AssignmentResponse struct {
	ID              uuid.UUID      `json:"id"`
	CourseID        uuid.UUID      `json:"course_id"`
	SectionID       *uuid.UUID     `json:"section_id,omitempty"`
	LessonID        *uuid.UUID     `json:"lesson_id,omitempty"`
	Title           string         `json:"title"`
	Description     string         `json:"description"`
	Instructions    string         `json:"instructions"`
	Type            AssignmentType `json:"type"`
	MaxScore        int            `json:"max_score"`
	PassingScore    int            `json:"passing_score"`
	DueDate         *time.Time     `json:"due_date,omitempty"`
	AllowLateSubmit bool           `json:"allow_late_submit"`
	LatePenalty     int            `json:"late_penalty_percent"`
	MaxAttempts     int            `json:"max_attempts"`
	TimeLimit       int            `json:"time_limit_minutes"`
	Attachments     []FileInfo     `json:"attachments,omitempty"`
	IsPublished     bool           `json:"is_published"`
	Position        int            `json:"position"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

type SubmissionResponse struct {
	ID            uuid.UUID  `json:"id"`
	AssignmentID  uuid.UUID  `json:"assignment_id"`
	LearnerID     uuid.UUID  `json:"learner_id"`
	Content       string     `json:"content,omitempty"`
	FileURL       string     `json:"file_url,omitempty"`
	Files         []FileInfo `json:"files,omitempty"`
	Score         *int       `json:"score,omitempty"`
	Feedback      string     `json:"feedback,omitempty"`
	Status        string     `json:"status"`
	AttemptNumber int        `json:"attempt_number"`
	IsLate        bool       `json:"is_late"`
	SubmittedAt   time.Time  `json:"submitted_at"`
	GradedAt      *time.Time `json:"graded_at,omitempty"`
	GradedBy      *uuid.UUID `json:"graded_by,omitempty"`
}

type PaginatedAssignmentsResponse struct {
	Assignments []AssignmentResponse `json:"assignments"`
	Total       int64                `json:"total"`
	Page        int                  `json:"page"`
	Limit       int                  `json:"limit"`
	TotalPages  int                  `json:"total_pages"`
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
