package instructor

import (
	"time"

	"github.com/google/uuid"
)

// Request DTOs

type CreateInstructorRequest struct {
	Email         string            `json:"email" binding:"required,email" example:"instructor@example.com"`
	Password      string            `json:"password" binding:"required,min=8" example:"password123"`
	FirstName     string            `json:"first_name" binding:"required,min=2" example:"John"`
	LastName      string            `json:"last_name" binding:"required,min=2" example:"Doe"`
	Phone         string            `json:"phone" binding:"omitempty" example:"+1234567890"`
	Bio           string            `json:"bio" binding:"omitempty"`
	Specialty     string            `json:"specialty" binding:"omitempty" example:"Web Development"`
	Qualification string            `json:"qualification" binding:"omitempty" example:"PhD in Computer Science"`
	Experience    int               `json:"experience_years" binding:"omitempty" example:"5"`
	SocialLinks   map[string]string `json:"social_links" binding:"omitempty"`
	Website       string            `json:"website" binding:"omitempty,url" example:"https://johndoe.com"`
}

type UpdateInstructorRequest struct {
	Bio           string            `json:"bio" binding:"omitempty"`
	Specialty     string            `json:"specialty" binding:"omitempty" example:"Web Development"`
	Qualification string            `json:"qualification" binding:"omitempty"`
	Experience    *int              `json:"experience_years" binding:"omitempty"`
	SocialLinks   map[string]string `json:"social_links" binding:"omitempty"`
	Website       string            `json:"website" binding:"omitempty,url"`
}

type VerifyInstructorRequest struct {
	IsVerified bool `json:"is_verified" binding:"required"`
}

// Response DTOs

type InstructorResponse struct {
	ID            uuid.UUID         `json:"id"`
	UserID        uuid.UUID         `json:"user_id"`
	Email         string            `json:"email"`
	FirstName     string            `json:"first_name"`
	LastName      string            `json:"last_name"`
	Phone         string            `json:"phone"`
	Avatar        string            `json:"avatar"`
	Bio           string            `json:"bio"`
	Specialty     string            `json:"specialty"`
	Qualification string            `json:"qualification"`
	Experience    int               `json:"experience_years"`
	Rating        float64           `json:"rating"`
	TotalStudents int               `json:"total_students"`
	TotalCourses  int               `json:"total_courses"`
	TotalReviews  int               `json:"total_reviews"`
	SocialLinks   map[string]string `json:"social_links"`
	Website       string            `json:"website"`
	IsVerified    bool              `json:"is_verified"`
	VerifiedAt    *time.Time        `json:"verified_at,omitempty"`
	IsActive      bool              `json:"is_active"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}

type InstructorPublicResponse struct {
	ID            uuid.UUID         `json:"id"`
	FirstName     string            `json:"first_name"`
	LastName      string            `json:"last_name"`
	Avatar        string            `json:"avatar"`
	Bio           string            `json:"bio"`
	Specialty     string            `json:"specialty"`
	Qualification string            `json:"qualification"`
	Experience    int               `json:"experience_years"`
	Rating        float64           `json:"rating"`
	TotalStudents int               `json:"total_students"`
	TotalCourses  int               `json:"total_courses"`
	TotalReviews  int               `json:"total_reviews"`
	SocialLinks   map[string]string `json:"social_links"`
	Website       string            `json:"website"`
	IsVerified    bool              `json:"is_verified"`
}

type PaginatedInstructorsResponse struct {
	Instructors []InstructorPublicResponse `json:"instructors"`
	Total       int64                      `json:"total"`
	Page        int                        `json:"page"`
	Limit       int                        `json:"limit"`
	TotalPages  int                        `json:"total_pages"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
