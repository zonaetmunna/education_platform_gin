package quiz

import (
	"time"

	"github.com/google/uuid"
)

// Quiz DTOs

type CreateQuizRequest struct {
	CourseID         uuid.UUID  `json:"course_id" binding:"required"`
	SectionID        *uuid.UUID `json:"section_id,omitempty"`
	LessonID         *uuid.UUID `json:"lesson_id,omitempty"`
	Title            string     `json:"title" binding:"required,min=3,max=255"`
	Description      string     `json:"description"`
	Instructions     string     `json:"instructions"`
	TimeLimit        int        `json:"time_limit_minutes"`
	MaxAttempts      int        `json:"max_attempts"`
	PassingScore     int        `json:"passing_score_percent"`
	ShuffleQuestions bool       `json:"shuffle_questions"`
	ShuffleOptions   bool       `json:"shuffle_options"`
	ShowResults      bool       `json:"show_results"`
	ShowAnswers      bool       `json:"show_answers"`
	Position         int        `json:"position"`
}

type PublishQuizRequest struct {
	IsPublished bool `json:"is_published"`
}

type UpdateQuizRequest struct {
	Title            *string `json:"title,omitempty" binding:"omitempty,min=3,max=255"`
	Description      *string `json:"description,omitempty"`
	Instructions     *string `json:"instructions,omitempty"`
	TimeLimit        *int    `json:"time_limit_minutes,omitempty"`
	MaxAttempts      *int    `json:"max_attempts,omitempty"`
	PassingScore     *int    `json:"passing_score_percent,omitempty"`
	ShuffleQuestions *bool   `json:"shuffle_questions,omitempty"`
	ShuffleOptions   *bool   `json:"shuffle_options,omitempty"`
	ShowResults      *bool   `json:"show_results,omitempty"`
	ShowAnswers      *bool   `json:"show_answers,omitempty"`
	IsPublished      *bool   `json:"is_published,omitempty"`
	Position         *int    `json:"position,omitempty"`
}

type QuizResponse struct {
	ID               uuid.UUID          `json:"id"`
	CourseID         uuid.UUID          `json:"course_id"`
	SectionID        *uuid.UUID         `json:"section_id,omitempty"`
	LessonID         *uuid.UUID         `json:"lesson_id,omitempty"`
	Title            string             `json:"title"`
	Description      string             `json:"description"`
	Instructions     string             `json:"instructions"`
	TimeLimit        int                `json:"time_limit_minutes"`
	MaxAttempts      int                `json:"max_attempts"`
	PassingScore     int                `json:"passing_score_percent"`
	ShuffleQuestions bool               `json:"shuffle_questions"`
	ShuffleOptions   bool               `json:"shuffle_options"`
	ShowResults      bool               `json:"show_results"`
	ShowAnswers      bool               `json:"show_answers"`
	IsPublished      bool               `json:"is_published"`
	Position         int                `json:"position"`
	TotalQuestions   int                `json:"total_questions"`
	TotalPoints      int                `json:"total_points"`
	Questions        []QuestionResponse `json:"questions,omitempty"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}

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

// Quiz Attempt DTOs

type StartQuizAttemptRequest struct {
	QuizID uuid.UUID `json:"quiz_id" binding:"required"`
}

type SubmitQuizAnswersRequest struct {
	Answers string `json:"answers" binding:"required"` // JSON array of answer objects
}

type QuizAttemptResponse struct {
	ID            uuid.UUID  `json:"id"`
	QuizID        uuid.UUID  `json:"quiz_id"`
	LearnerID     uuid.UUID  `json:"learner_id"`
	Score         int        `json:"score"`
	TotalPoints   int        `json:"total_points"`
	Percentage    float64    `json:"percentage"`
	IsPassed      bool       `json:"is_passed"`
	AttemptNumber int        `json:"attempt_number"`
	Answers       string     `json:"answers,omitempty"`
	StartedAt     time.Time  `json:"started_at"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
	TimeSpent     int        `json:"time_spent_seconds"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type QuizResultResponse struct {
	Attempt   QuizAttemptResponse `json:"attempt"`
	Quiz      QuizResponse        `json:"quiz"`
	Questions []QuestionResponse  `json:"questions,omitempty"` // With answers if show_answers is true
}

// Pagination

type PaginatedQuizzesResponse struct {
	Quizzes    []QuizResponse `json:"quizzes"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	TotalPages int            `json:"total_pages"`
}

type PaginatedAttemptsResponse struct {
	Attempts   []QuizAttemptResponse `json:"attempts"`
	Total      int64                 `json:"total"`
	Page       int                   `json:"page"`
	Limit      int                   `json:"limit"`
	TotalPages int                   `json:"total_pages"`
}

// Message response
type MessageResponse struct {
	Message string `json:"message"`
}
