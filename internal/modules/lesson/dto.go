package lesson

import (
	"time"

	"github.com/google/uuid"
)

// Lesson DTOs

type CreateLessonRequest struct {
	SectionID   uuid.UUID `json:"section_id" binding:"required"`
	CourseID    uuid.UUID `json:"course_id" binding:"required"`
	Title       string    `json:"title" binding:"required,min=3,max=255"`
	Description string    `json:"description"`
	ContentType string    `json:"content_type"`
	ContentURL  string    `json:"content_url"`
	Content     string    `json:"content"`
	Duration    int       `json:"duration_minutes"`
	Position    int       `json:"position"`
	IsPreview   bool      `json:"is_preview"`
	IsMandatory bool      `json:"is_mandatory"`
	Resources   string    `json:"resources"`
}

type UpdateLessonRequest struct {
	Title       *string `json:"title,omitempty" binding:"omitempty,min=3,max=255"`
	Description *string `json:"description,omitempty"`
	ContentType *string `json:"content_type,omitempty"`
	ContentURL  *string `json:"content_url,omitempty"`
	Content     *string `json:"content,omitempty"`
	Duration    *int    `json:"duration_minutes,omitempty"`
	Position    *int    `json:"position,omitempty"`
	IsPreview   *bool   `json:"is_preview,omitempty"`
	IsPublished *bool   `json:"is_published,omitempty"`
	IsMandatory *bool   `json:"is_mandatory,omitempty"`
	Resources   *string `json:"resources,omitempty"`
}

type LessonResponse struct {
	ID          uuid.UUID `json:"id"`
	SectionID   uuid.UUID `json:"section_id"`
	CourseID    uuid.UUID `json:"course_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	ContentType string    `json:"content_type"`
	ContentURL  string    `json:"content_url"`
	Content     string    `json:"content"`
	Duration    int       `json:"duration_minutes"`
	Position    int       `json:"position"`
	IsPreview   bool      `json:"is_preview"`
	IsPublished bool      `json:"is_published"`
	IsMandatory bool      `json:"is_mandatory"`
	Resources   string    `json:"resources"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

// Note: Lesson progress DTOs are now in the progress module
// Use progress.UpdateItemProgressRequest and progress.ItemProgressResponse
