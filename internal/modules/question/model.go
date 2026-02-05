package question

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

// Question - Quiz question
type Question struct {
	ID            uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	QuizID        uuid.UUID      `gorm:"type:uuid;not null;index" json:"quiz_id"`
	Type          QuestionType   `gorm:"type:varchar(20);default:'multiple_choice'" json:"type"`
	Question      string         `gorm:"type:text;not null" json:"question"`
	Options       string         `gorm:"type:text" json:"options"`        // JSON array for multiple choice
	CorrectAnswer string         `gorm:"type:text" json:"correct_answer"` // JSON for multiple answers or single answer
	Explanation   string         `gorm:"type:text" json:"explanation"`
	Points        int            `gorm:"default:1" json:"points"`
	Position      int            `gorm:"default:0" json:"position"`
	ImageURL      string         `gorm:"size:500" json:"image_url"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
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
