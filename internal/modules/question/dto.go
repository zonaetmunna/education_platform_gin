package question

import (
	"time"

	"github.com/google/uuid"
)

// Question DTOs

type CreateQuestionRequest struct {
	QuizID        uuid.UUID    `json:"quiz_id" binding:"required"`
	Type          QuestionType `json:"type" binding:"required"`
	Question      string       `json:"question" binding:"required"`
	Options       string       `json:"options"`        // JSON array for multiple choice
	CorrectAnswer string       `json:"correct_answer"` // JSON for multiple answers or single answer
	Explanation   string       `json:"explanation"`
	Points        int          `json:"points"`
	Position      int          `json:"position"`
	ImageURL      string       `json:"image_url"`
}

type UpdateQuestionRequest struct {
	Type          *QuestionType `json:"type,omitempty"`
	Question      *string       `json:"question,omitempty"`
	Options       *string       `json:"options,omitempty"`
	CorrectAnswer *string       `json:"correct_answer,omitempty"`
	Explanation   *string       `json:"explanation,omitempty"`
	Points        *int          `json:"points,omitempty"`
	Position      *int          `json:"position,omitempty"`
	ImageURL      *string       `json:"image_url,omitempty"`
}

type QuestionResponse struct {
	ID            uuid.UUID    `json:"id"`
	QuizID        uuid.UUID    `json:"quiz_id"`
	Type          QuestionType `json:"type"`
	Question      string       `json:"question"`
	Options       string       `json:"options"`
	CorrectAnswer string       `json:"correct_answer,omitempty"` // Hidden for learners during quiz
	Explanation   string       `json:"explanation,omitempty"`    // Hidden for learners during quiz
	Points        int          `json:"points"`
	Position      int          `json:"position"`
	ImageURL      string       `json:"image_url"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

type BulkCreateQuestionsRequest struct {
	QuizID    uuid.UUID               `json:"quiz_id" binding:"required"`
	Questions []CreateQuestionRequest `json:"questions" binding:"required,min=1"`
}

type ReorderQuestionsRequest struct {
	Questions []struct {
		ID       uuid.UUID `json:"id" binding:"required"`
		Position int       `json:"position" binding:"required"`
	} `json:"questions" binding:"required,min=1"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
