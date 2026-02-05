package curriculum

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CurriculumItemType represents the type of curriculum item
type CurriculumItemType string

const (
	ItemTypeSection    CurriculumItemType = "section"
	ItemTypeLesson     CurriculumItemType = "lesson"
	ItemTypeAssignment CurriculumItemType = "assignment"
	ItemTypeQuiz       CurriculumItemType = "quiz"
)

// CurriculumItem - Links sections, lessons, assignments, and quizzes to a course
type CurriculumItem struct {
	ID          uuid.UUID          `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CourseID    uuid.UUID          `gorm:"type:uuid;not null;index" json:"course_id"`
	ItemType    CurriculumItemType `gorm:"type:varchar(20);not null" json:"item_type"`
	ItemID      uuid.UUID          `gorm:"type:uuid;not null" json:"item_id"`          // References section/lesson/assignment/quiz
	ParentID    *uuid.UUID         `gorm:"type:uuid;index" json:"parent_id,omitempty"` // For hierarchical structure
	Position    int                `gorm:"default:0" json:"position"`
	IsMandatory bool               `gorm:"default:true" json:"is_mandatory"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	DeletedAt   gorm.DeletedAt     `gorm:"index" json:"-"`
}

func (c *CurriculumItem) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

func (CurriculumItem) TableName() string {
	return "curriculum_items"
}
