package lesson

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Lesson - Individual lesson within a section
type Lesson struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	SectionID   uuid.UUID      `gorm:"type:uuid;not null;index" json:"section_id"`
	CourseID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"course_id"`
	Title       string         `gorm:"size:255;not null" json:"title"`
	Description string         `gorm:"type:text" json:"description"`
	ContentType string         `gorm:"size:50;default:'video'" json:"content_type"` // video, text, pdf, quiz
	ContentURL  string         `gorm:"size:500" json:"content_url"`
	Content     string         `gorm:"type:text" json:"content"` // For text lessons
	Duration    int            `gorm:"default:0" json:"duration_minutes"`
	Position    int            `gorm:"default:0" json:"position"`
	IsPreview   bool           `gorm:"default:false" json:"is_preview"`
	IsPublished bool           `gorm:"default:false" json:"is_published"`
	IsMandatory bool           `gorm:"default:true" json:"is_mandatory"`
	Resources   string         `gorm:"type:text" json:"resources"` // JSON array of resources
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (l *Lesson) BeforeCreate(tx *gorm.DB) error {
	if l.ID == uuid.Nil {
		l.ID = uuid.New()
	}
	return nil
}

func (Lesson) TableName() string {
	return "lessons"
}

// Note: Lesson progress is now tracked via the progress module
// using CurriculumItemProgress which tracks all curriculum item types
