package learner

import (
	"time"

	"github.com/google/uuid"
)

// Request DTOs

type CreateLearnerRequest struct {
	Email         string   `json:"email" binding:"required,email" example:"learner@example.com"`
	Password      string   `json:"password" binding:"required,min=8" example:"password123"`
	FirstName     string   `json:"first_name" binding:"required,min=2" example:"John"`
	LastName      string   `json:"last_name" binding:"required,min=2" example:"Doe"`
	Phone         string   `json:"phone" binding:"omitempty" example:"+1234567890"`
	Bio           string   `json:"bio" binding:"omitempty"`
	Interests     []string `json:"interests" binding:"omitempty"`
	SkillLevel    string   `json:"skill_level" binding:"omitempty,oneof=beginner intermediate advanced" example:"beginner"`
	LearningGoals []string `json:"learning_goals" binding:"omitempty"`
}

type UpdateLearnerRequest struct {
	Bio           string   `json:"bio" binding:"omitempty"`
	Interests     []string `json:"interests" binding:"omitempty"`
	SkillLevel    string   `json:"skill_level" binding:"omitempty,oneof=beginner intermediate advanced"`
	LearningGoals []string `json:"learning_goals" binding:"omitempty"`
}

type UpdateLearnerStatsRequest struct {
	TotalCoursesEnrolled  *int     `json:"total_courses_enrolled" binding:"omitempty"`
	TotalCoursesCompleted *int     `json:"total_courses_completed" binding:"omitempty"`
	TotalLearningHours    *float64 `json:"total_learning_hours" binding:"omitempty"`
	Certificates          *int     `json:"certificates" binding:"omitempty"`
	CurrentStreak         *int     `json:"current_streak" binding:"omitempty"`
	LongestStreak         *int     `json:"longest_streak" binding:"omitempty"`
}

// Response DTOs

type LearnerResponse struct {
	ID                    uuid.UUID  `json:"id"`
	UserID                uuid.UUID  `json:"user_id"`
	Email                 string     `json:"email"`
	FirstName             string     `json:"first_name"`
	LastName              string     `json:"last_name"`
	Phone                 string     `json:"phone"`
	Avatar                string     `json:"avatar"`
	Bio                   string     `json:"bio"`
	Interests             []string   `json:"interests"`
	SkillLevel            string     `json:"skill_level"`
	LearningGoals         []string   `json:"learning_goals"`
	TotalCoursesEnrolled  int        `json:"total_courses_enrolled"`
	TotalCoursesCompleted int        `json:"total_courses_completed"`
	TotalLearningHours    float64    `json:"total_learning_hours"`
	Certificates          int        `json:"certificates"`
	CurrentStreak         int        `json:"current_streak"`
	LongestStreak         int        `json:"longest_streak"`
	LastActiveAt          *time.Time `json:"last_active_at,omitempty"`
	IsActive              bool       `json:"is_active"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

type LearnerPublicResponse struct {
	ID                    uuid.UUID `json:"id"`
	FirstName             string    `json:"first_name"`
	LastName              string    `json:"last_name"`
	Avatar                string    `json:"avatar"`
	Bio                   string    `json:"bio"`
	SkillLevel            string    `json:"skill_level"`
	TotalCoursesCompleted int       `json:"total_courses_completed"`
	Certificates          int       `json:"certificates"`
	CurrentStreak         int       `json:"current_streak"`
}

type LearnerStatsResponse struct {
	TotalCoursesEnrolled  int     `json:"total_courses_enrolled"`
	TotalCoursesCompleted int     `json:"total_courses_completed"`
	TotalLearningHours    float64 `json:"total_learning_hours"`
	Certificates          int     `json:"certificates"`
	CurrentStreak         int     `json:"current_streak"`
	LongestStreak         int     `json:"longest_streak"`
	CompletionRate        float64 `json:"completion_rate"`
}

type PaginatedLearnersResponse struct {
	Learners   []LearnerPublicResponse `json:"learners"`
	Total      int64                   `json:"total"`
	Page       int                     `json:"page"`
	Limit      int                     `json:"limit"`
	TotalPages int                     `json:"total_pages"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
