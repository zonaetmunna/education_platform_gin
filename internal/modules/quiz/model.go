package quiz

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type QuestionType string

const (
	QuestionMultipleChoice QuestionType = "multiple_choice"
	QuestionTrueFalse      QuestionType = "true_false"
	QuestionShortAnswer    QuestionType = "short_answer"
	QuestionFillBlank      QuestionType = "fill_blank"
)

// Quiz - Quiz for assessments
type Quiz struct {
	ID              uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CourseID        uuid.UUID      `gorm:"type:uuid;not null;index" json:"course_id"`
	SectionID       *uuid.UUID     `gorm:"type:uuid;index" json:"section_id,omitempty"`
	LessonID        *uuid.UUID     `gorm:"type:uuid;index" json:"lesson_id,omitempty"`
	Title           string         `gorm:"size:255;not null" json:"title"`
	Description     string         `gorm:"type:text" json:"description"`
	Instructions    string         `gorm:"type:text" json:"instructions"`
	TimeLimit       int            `gorm:"default:0" json:"time_limit_minutes"`
	MaxAttempts     int            `gorm:"default:1" json:"max_attempts"`
	PassingScore    int            `gorm:"default:60" json:"passing_score_percent"`
	ShuffleQuestions bool          `gorm:"default:false" json:"shuffle_questions"`
	ShuffleOptions  bool           `gorm:"default:false" json:"shuffle_options"`
	ShowResults     bool           `gorm:"default:true" json:"show_results"`
	ShowAnswers     bool           `gorm:"default:false" json:"show_answers"`
	IsPublished     bool           `gorm:"default:false" json:"is_published"`
	Position        int            `gorm:"default:0" json:"position"`
	TotalQuestions  int            `gorm:"default:0" json:"total_questions"`
	TotalPoints     int            `gorm:"default:0" json:"total_points"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

func (q *Quiz) BeforeCreate(tx *gorm.DB) error {
	if q.ID == uuid.Nil {
		q.ID = uuid.New()
	}
	return nil
}

func (Quiz) TableName() string {
	return "quizzes"
}

// Question - Quiz question
type Question struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	QuizID       uuid.UUID      `gorm:"type:uuid;not null;index" json:"quiz_id"`
	Type         QuestionType   `gorm:"type:varchar(20);default:'multiple_choice'" json:"type"`
	Question     string         `gorm:"type:text;not null" json:"question"`
	Options      string         `gorm:"type:text" json:"options"`        // JSON array for multiple choice
	CorrectAnswer string        `gorm:"type:text" json:"correct_answer"` // JSON for multiple answers or single answer
	Explanation  string         `gorm:"type:text" json:"explanation"`
	Points       int            `gorm:"default:1" json:"points"`
	Position     int            `gorm:"default:0" json:"position"`
	ImageURL     string         `gorm:"size:500" json:"image_url"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (q *Question) BeforeCreate(tx *gorm.DB) error {
	if q.ID == uuid.Nil {
		q.ID = uuid.New()
	}
	return nil
}

func (Question) TableName() string {
	return "questions"
}

// QuizAttempt - Learner's quiz attempt
type QuizAttempt struct {
	ID            uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	QuizID        uuid.UUID      `gorm:"type:uuid;not null;index" json:"quiz_id"`
	LearnerID     uuid.UUID      `gorm:"type:uuid;not null;index" json:"learner_id"`
	Score         int            `gorm:"default:0" json:"score"`
	TotalPoints   int            `gorm:"default:0" json:"total_points"`
	Percentage    float64        `gorm:"type:decimal(5,2);default:0" json:"percentage"`
	IsPassed      bool           `gorm:"default:false" json:"is_passed"`
	AttemptNumber int            `gorm:"default:1" json:"attempt_number"`
	Answers       string         `gorm:"type:text" json:"answers"` // JSON array of answers
	StartedAt     time.Time      `json:"started_at"`
	CompletedAt   *time.Time     `json:"completed_at,omitempty"`
	TimeSpent     int            `gorm:"default:0" json:"time_spent_seconds"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

func (a *QuizAttempt) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	if a.StartedAt.IsZero() {
		a.StartedAt = time.Now()
	}
	return nil
}

func (QuizAttempt) TableName() string {
	return "quiz_attempts"
}
