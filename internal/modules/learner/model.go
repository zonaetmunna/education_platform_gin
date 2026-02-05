package learner

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Learner - Learner-specific data linked to User
type Learner struct {
	ID                    uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID                uuid.UUID      `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	Bio                   string         `gorm:"type:text" json:"bio"`
	Interests             string         `gorm:"type:text" json:"interests"`                           // JSON array
	SkillLevel            string         `gorm:"size:50;default:'beginner'" json:"skill_level"`        // beginner, intermediate, advanced
	LearningGoals         string         `gorm:"type:text" json:"learning_goals"`                      // JSON array
	TotalCoursesEnrolled  int            `gorm:"default:0" json:"total_courses_enrolled"`
	TotalCoursesCompleted int            `gorm:"default:0" json:"total_courses_completed"`
	TotalLearningHours    float64        `gorm:"type:decimal(10,2);default:0" json:"total_learning_hours"`
	Certificates          int            `gorm:"default:0" json:"certificates"`
	CurrentStreak         int            `gorm:"default:0" json:"current_streak"`
	LongestStreak         int            `gorm:"default:0" json:"longest_streak"`
	LastActiveAt          *time.Time     `json:"last_active_at,omitempty"`
	CreatedAt             time.Time      `json:"created_at"`
	UpdatedAt             time.Time      `json:"updated_at"`
	DeletedAt             gorm.DeletedAt `gorm:"index" json:"-"`
}

func (l *Learner) BeforeCreate(tx *gorm.DB) error {
	if l.ID == uuid.Nil {
		l.ID = uuid.New()
	}
	return nil
}

func (Learner) TableName() string {
	return "learners"
}
