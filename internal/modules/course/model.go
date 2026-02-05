package course

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CourseStatus string
type CourseLevel string

const (
	StatusDraft     CourseStatus = "draft"
	StatusPublished CourseStatus = "published"
	StatusArchived  CourseStatus = "archived"

	LevelBeginner     CourseLevel = "beginner"
	LevelIntermediate CourseLevel = "intermediate"
	LevelAdvanced     CourseLevel = "advanced"
)

// Course - Main course entity
type Course struct {
	ID              uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	InstructorID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"instructor_id"`
	Title           string         `gorm:"size:255;not null" json:"title"`
	Slug            string         `gorm:"size:255;uniqueIndex;not null" json:"slug"`
	Description     string         `gorm:"type:text" json:"description"`
	ShortDescription string        `gorm:"size:500" json:"short_description"`
	Thumbnail       string         `gorm:"size:500" json:"thumbnail"`
	PreviewVideo    string         `gorm:"size:500" json:"preview_video"`
	Price           float64        `gorm:"type:decimal(10,2);default:0" json:"price"`
	DiscountPrice   *float64       `gorm:"type:decimal(10,2)" json:"discount_price,omitempty"`
	Currency        string         `gorm:"size:3;default:'USD'" json:"currency"`
	Language        string         `gorm:"size:50;default:'English'" json:"language"`
	Level           CourseLevel    `gorm:"type:varchar(20);default:'beginner'" json:"level"`
	Status          CourseStatus   `gorm:"type:varchar(20);default:'draft'" json:"status"`
	Category        string         `gorm:"size:100" json:"category"`
	Tags            string         `gorm:"type:text" json:"tags"` // JSON array
	Requirements    string         `gorm:"type:text" json:"requirements"` // JSON array
	WhatYouLearn    string         `gorm:"type:text" json:"what_you_learn"` // JSON array
	Duration        int            `gorm:"default:0" json:"duration_minutes"`
	TotalLessons    int            `gorm:"default:0" json:"total_lessons"`
	TotalSections   int            `gorm:"default:0" json:"total_sections"`
	TotalEnrolled   int            `gorm:"default:0" json:"total_enrolled"`
	Rating          float64        `gorm:"type:decimal(3,2);default:0" json:"rating"`
	TotalReviews    int            `gorm:"default:0" json:"total_reviews"`
	IsFeatured      bool           `gorm:"default:false" json:"is_featured"`
	PublishedAt     *time.Time     `json:"published_at,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

func (c *Course) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

func (Course) TableName() string {
	return "courses"
}

// CourseEnrollment - Tracks student enrollments
type CourseEnrollment struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CourseID     uuid.UUID      `gorm:"type:uuid;not null;index" json:"course_id"`
	LearnerID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"learner_id"`
	Progress     float64        `gorm:"type:decimal(5,2);default:0" json:"progress"`
	IsCompleted  bool           `gorm:"default:false" json:"is_completed"`
	CompletedAt  *time.Time     `json:"completed_at,omitempty"`
	LastAccessAt *time.Time     `json:"last_access_at,omitempty"`
	EnrolledAt   time.Time      `json:"enrolled_at"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (e *CourseEnrollment) BeforeCreate(tx *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	if e.EnrolledAt.IsZero() {
		e.EnrolledAt = time.Now()
	}
	return nil
}

func (CourseEnrollment) TableName() string {
	return "course_enrollments"
}
