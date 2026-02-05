package admin

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Admin - Admin-specific data linked to User
type Admin struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID      uuid.UUID      `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	Department  string         `gorm:"size:100" json:"department"`
	Position    string         `gorm:"size:100" json:"position"`
	Permissions string         `gorm:"type:text" json:"permissions"` // JSON array of permissions
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (a *Admin) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}

func (Admin) TableName() string {
	return "admins"
}

// SuperAdmin - Super admin specific data (highest level access)
type SuperAdmin struct {
	ID             uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID         uuid.UUID      `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	AccessLevel    int            `gorm:"default:10" json:"access_level"`
	CanManageRoles bool           `gorm:"default:true" json:"can_manage_roles"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

func (s *SuperAdmin) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

func (SuperAdmin) TableName() string {
	return "super_admins"
}
