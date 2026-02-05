package curriculum

import (
	"time"

	"github.com/google/uuid"
)

// Curriculum Item DTOs

type AddCurriculumItemRequest struct {
	CourseID    uuid.UUID          `json:"course_id" binding:"required"`
	ItemType    CurriculumItemType `json:"item_type" binding:"required"`
	ItemID      uuid.UUID          `json:"item_id" binding:"required"`
	ParentID    *uuid.UUID         `json:"parent_id,omitempty"`
	Position    int                `json:"position"`
	IsMandatory bool               `json:"is_mandatory"`
}

type UpdateCurriculumItemRequest struct {
	Position    *int  `json:"position,omitempty"`
	IsMandatory *bool `json:"is_mandatory,omitempty"`
}

type CurriculumItemResponse struct {
	ID          uuid.UUID          `json:"id"`
	CourseID    uuid.UUID          `json:"course_id"`
	ItemType    CurriculumItemType `json:"item_type"`
	ItemID      uuid.UUID          `json:"item_id"`
	ParentID    *uuid.UUID         `json:"parent_id,omitempty"`
	Position    int                `json:"position"`
	IsMandatory bool               `json:"is_mandatory"`
	ItemDetails interface{}        `json:"item_details,omitempty"` // The actual section/lesson/assignment/quiz data
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

type ReorderCurriculumItemsRequest struct {
	Items []struct {
		ID       uuid.UUID `json:"id" binding:"required"`
		Position int       `json:"position" binding:"required"`
	} `json:"items" binding:"required,min=1"`
}

// Full Curriculum Response

type CurriculumItemDetail struct {
	CurriculumItem CurriculumItemResponse `json:"curriculum_item"`
	Children       []CurriculumItemDetail `json:"children,omitempty"`
}

type FullCurriculumResponse struct {
	CourseID         uuid.UUID              `json:"course_id"`
	Items            []CurriculumItemDetail `json:"items"`
	TotalItems       int                    `json:"total_items"`
	TotalSections    int                    `json:"total_sections"`
	TotalLessons     int                    `json:"total_lessons"`
	TotalQuizzes     int                    `json:"total_quizzes"`
	TotalAssignments int                    `json:"total_assignments"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
