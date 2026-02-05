package instructor

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Instructor - Instructor-specific data linked to User
type Instructor struct {
	ID            uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID        uuid.UUID      `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	Bio           string         `gorm:"type:text" json:"bio"`
	Specialty     string         `gorm:"size:200" json:"specialty"`
	Qualification string         `gorm:"size:500" json:"qualification"`
	Experience    int            `gorm:"default:0" json:"experience_years"`
	Rating        float64        `gorm:"type:decimal(3,2);default:0" json:"rating"`
	TotalStudents int            `gorm:"default:0" json:"total_students"`
	TotalCourses  int            `gorm:"default:0" json:"total_courses"`
	TotalReviews  int            `gorm:"default:0" json:"total_reviews"`
	SocialLinks   string         `gorm:"type:text" json:"social_links"` // JSON object
	Website       string         `gorm:"size:255" json:"website"`
	IsVerified    bool           `gorm:"default:false" json:"is_verified"`
	VerifiedAt    *time.Time     `json:"verified_at,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

func (i *Instructor) BeforeCreate(tx *gorm.DB) error {
	if i.ID == uuid.Nil {
		i.ID = uuid.New()
	}
	return nil
}

func (Instructor) TableName() string {
	return "instructors"
}
