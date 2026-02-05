package course

import (
	"time"

	"github.com/google/uuid"
)

// Request DTOs

type CreateCourseRequest struct {
	Title            string   `json:"title" binding:"required,min=3,max=255"`
	Description      string   `json:"description" binding:"omitempty"`
	ShortDescription string   `json:"short_description" binding:"omitempty,max=500"`
	Thumbnail        string   `json:"thumbnail" binding:"omitempty,url"`
	PreviewVideo     string   `json:"preview_video" binding:"omitempty,url"`
	Price            float64  `json:"price" binding:"omitempty,min=0"`
	DiscountPrice    *float64 `json:"discount_price" binding:"omitempty,min=0"`
	Currency         string   `json:"currency" binding:"omitempty,len=3"`
	Language         string   `json:"language" binding:"omitempty"`
	Level            string   `json:"level" binding:"omitempty,oneof=beginner intermediate advanced"`
	Category         string   `json:"category" binding:"omitempty"`
	Tags             []string `json:"tags" binding:"omitempty"`
	Requirements     []string `json:"requirements" binding:"omitempty"`
	WhatYouLearn     []string `json:"what_you_learn" binding:"omitempty"`
}

type UpdateCourseRequest struct {
	Title            string   `json:"title" binding:"omitempty,min=3,max=255"`
	Description      string   `json:"description" binding:"omitempty"`
	ShortDescription string   `json:"short_description" binding:"omitempty,max=500"`
	Thumbnail        string   `json:"thumbnail" binding:"omitempty"`
	PreviewVideo     string   `json:"preview_video" binding:"omitempty"`
	Price            *float64 `json:"price" binding:"omitempty,min=0"`
	DiscountPrice    *float64 `json:"discount_price" binding:"omitempty,min=0"`
	Currency         string   `json:"currency" binding:"omitempty,len=3"`
	Language         string   `json:"language" binding:"omitempty"`
	Level            string   `json:"level" binding:"omitempty,oneof=beginner intermediate advanced"`
	Category         string   `json:"category" binding:"omitempty"`
	Tags             []string `json:"tags" binding:"omitempty"`
	Requirements     []string `json:"requirements" binding:"omitempty"`
	WhatYouLearn     []string `json:"what_you_learn" binding:"omitempty"`
}

type PublishCourseRequest struct {
	Status string `json:"status" binding:"required,oneof=draft published archived"`
}

type EnrollCourseRequest struct {
	CourseID string `json:"course_id" binding:"required,uuid"`
}

type UpdateProgressRequest struct {
	Progress    float64 `json:"progress" binding:"required,min=0,max=100"`
	IsCompleted bool    `json:"is_completed" binding:"omitempty"`
}

type CourseFilterQuery struct {
	Page       int    `form:"page" binding:"omitempty,min=1"`
	Limit      int    `form:"limit" binding:"omitempty,min=1,max=100"`
	Category   string `form:"category" binding:"omitempty"`
	Level      string `form:"level" binding:"omitempty,oneof=beginner intermediate advanced"`
	MinPrice   *float64 `form:"min_price" binding:"omitempty,min=0"`
	MaxPrice   *float64 `form:"max_price" binding:"omitempty,min=0"`
	IsFree     *bool  `form:"is_free" binding:"omitempty"`
	Search     string `form:"search" binding:"omitempty"`
	SortBy     string `form:"sort_by" binding:"omitempty,oneof=newest popular rating price"`
	InstructorID string `form:"instructor_id" binding:"omitempty,uuid"`
}

// Response DTOs

type CourseResponse struct {
	ID               uuid.UUID   `json:"id"`
	InstructorID     uuid.UUID   `json:"instructor_id"`
	InstructorName   string      `json:"instructor_name,omitempty"`
	Title            string      `json:"title"`
	Slug             string      `json:"slug"`
	Description      string      `json:"description"`
	ShortDescription string      `json:"short_description"`
	Thumbnail        string      `json:"thumbnail"`
	PreviewVideo     string      `json:"preview_video"`
	Price            float64     `json:"price"`
	DiscountPrice    *float64    `json:"discount_price,omitempty"`
	Currency         string      `json:"currency"`
	Language         string      `json:"language"`
	Level            CourseLevel `json:"level"`
	Status           CourseStatus `json:"status"`
	Category         string      `json:"category"`
	Tags             []string    `json:"tags"`
	Requirements     []string    `json:"requirements"`
	WhatYouLearn     []string    `json:"what_you_learn"`
	Duration         int         `json:"duration_minutes"`
	TotalLessons     int         `json:"total_lessons"`
	TotalSections    int         `json:"total_sections"`
	TotalEnrolled    int         `json:"total_enrolled"`
	Rating           float64     `json:"rating"`
	TotalReviews     int         `json:"total_reviews"`
	IsFeatured       bool        `json:"is_featured"`
	PublishedAt      *time.Time  `json:"published_at,omitempty"`
	CreatedAt        time.Time   `json:"created_at"`
	UpdatedAt        time.Time   `json:"updated_at"`
}

type CourseListResponse struct {
	ID               uuid.UUID   `json:"id"`
	InstructorID     uuid.UUID   `json:"instructor_id"`
	InstructorName   string      `json:"instructor_name,omitempty"`
	Title            string      `json:"title"`
	Slug             string      `json:"slug"`
	ShortDescription string      `json:"short_description"`
	Thumbnail        string      `json:"thumbnail"`
	Price            float64     `json:"price"`
	DiscountPrice    *float64    `json:"discount_price,omitempty"`
	Currency         string      `json:"currency"`
	Level            CourseLevel `json:"level"`
	Category         string      `json:"category"`
	Duration         int         `json:"duration_minutes"`
	TotalLessons     int         `json:"total_lessons"`
	TotalEnrolled    int         `json:"total_enrolled"`
	Rating           float64     `json:"rating"`
	TotalReviews     int         `json:"total_reviews"`
	IsFeatured       bool        `json:"is_featured"`
}

type EnrollmentResponse struct {
	ID           uuid.UUID  `json:"id"`
	CourseID     uuid.UUID  `json:"course_id"`
	CourseTitle  string     `json:"course_title,omitempty"`
	LearnerID    uuid.UUID  `json:"learner_id"`
	Progress     float64    `json:"progress"`
	IsCompleted  bool       `json:"is_completed"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	LastAccessAt *time.Time `json:"last_access_at,omitempty"`
	EnrolledAt   time.Time  `json:"enrolled_at"`
}

type PaginatedCoursesResponse struct {
	Courses    []CourseListResponse `json:"courses"`
	Total      int64                `json:"total"`
	Page       int                  `json:"page"`
	Limit      int                  `json:"limit"`
	TotalPages int                  `json:"total_pages"`
}

type PaginatedEnrollmentsResponse struct {
	Enrollments []EnrollmentResponse `json:"enrollments"`
	Total       int64                `json:"total"`
	Page        int                  `json:"page"`
	Limit       int                  `json:"limit"`
	TotalPages  int                  `json:"total_pages"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
