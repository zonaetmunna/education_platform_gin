package admin

import (
	"time"

	"github.com/google/uuid"
)

// Request DTOs

type CreateAdminRequest struct {
	Email       string   `json:"email" binding:"required,email" example:"admin@example.com"`
	Password    string   `json:"password" binding:"required,min=8" example:"password123"`
	FirstName   string   `json:"first_name" binding:"required,min=2" example:"John"`
	LastName    string   `json:"last_name" binding:"required,min=2" example:"Doe"`
	Department  string   `json:"department" binding:"omitempty" example:"IT"`
	Position    string   `json:"position" binding:"omitempty" example:"System Admin"`
	Permissions []string `json:"permissions" binding:"omitempty"`
}

type UpdateAdminRequest struct {
	Department  string   `json:"department" binding:"omitempty" example:"IT"`
	Position    string   `json:"position" binding:"omitempty" example:"System Admin"`
	Permissions []string `json:"permissions" binding:"omitempty"`
}

type CreateSuperAdminRequest struct {
	Email          string `json:"email" binding:"required,email" example:"super@example.com"`
	Password       string `json:"password" binding:"required,min=8" example:"password123"`
	FirstName      string `json:"first_name" binding:"required,min=2" example:"Super"`
	LastName       string `json:"last_name" binding:"required,min=2" example:"Admin"`
	AccessLevel    int    `json:"access_level" binding:"omitempty" example:"10"`
	CanManageRoles *bool  `json:"can_manage_roles" binding:"omitempty"`
}

type UpdateSuperAdminRequest struct {
	AccessLevel    *int  `json:"access_level" binding:"omitempty" example:"10"`
	CanManageRoles *bool `json:"can_manage_roles" binding:"omitempty"`
}

// Response DTOs

type AdminResponse struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	Email       string    `json:"email"`
	FirstName   string    `json:"first_name"`
	LastName    string    `json:"last_name"`
	Department  string    `json:"department"`
	Position    string    `json:"position"`
	Permissions []string  `json:"permissions"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type SuperAdminResponse struct {
	ID             uuid.UUID `json:"id"`
	UserID         uuid.UUID `json:"user_id"`
	Email          string    `json:"email"`
	FirstName      string    `json:"first_name"`
	LastName       string    `json:"last_name"`
	AccessLevel    int       `json:"access_level"`
	CanManageRoles bool      `json:"can_manage_roles"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type PaginatedAdminsResponse struct {
	Admins     []AdminResponse `json:"admins"`
	Total      int64           `json:"total"`
	Page       int             `json:"page"`
	Limit      int             `json:"limit"`
	TotalPages int             `json:"total_pages"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
