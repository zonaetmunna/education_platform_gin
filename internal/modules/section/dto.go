package section

import (
	"time"

	"github.com/google/uuid"
)

// Section DTOs

type CreateSectionRequest struct {
	CourseID    uuid.UUID `json:"course_id" binding:"required"`
	Title       string    `json:"title" binding:"required,min=3,max=255"`
	Description string    `json:"description"`
	Position    int       `json:"position"`
	Duration    int       `json:"duration_minutes"`
}

type UpdateSectionRequest struct {
	Title       *string `json:"title,omitempty" binding:"omitempty,min=3,max=255"`
	Description *string `json:"description,omitempty"`
	Position    *int    `json:"position,omitempty"`
	Duration    *int    `json:"duration_minutes,omitempty"`
	IsPublished *bool   `json:"is_published,omitempty"`
}

type SectionResponse struct {
	ID          uuid.UUID `json:"id"`
	CourseID    uuid.UUID `json:"course_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Position    int       `json:"position"`
	Duration    int       `json:"duration_minutes"`
	IsPublished bool      `json:"is_published"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
