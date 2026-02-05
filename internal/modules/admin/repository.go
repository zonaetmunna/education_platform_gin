package admin

import (
	"errors"

	"education_platform_gin/internal/modules/user"
	"education_platform_gin/internal/pkg/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrAdminNotFound      = errors.New("admin not found")
	ErrSuperAdminNotFound = errors.New("super admin not found")
)

type Repository interface {
	// Admin operations
	CreateAdmin(admin *Admin) error
	GetAdminByID(id uuid.UUID) (*Admin, error)
	GetAdminByUserID(userID uuid.UUID) (*Admin, error)
	GetAllAdmins(offset, limit int) ([]Admin, int64, error)
	UpdateAdmin(admin *Admin) error
	DeleteAdmin(id uuid.UUID) error

	// SuperAdmin operations
	CreateSuperAdmin(superAdmin *SuperAdmin) error
	GetSuperAdminByID(id uuid.UUID) (*SuperAdmin, error)
	GetSuperAdminByUserID(userID uuid.UUID) (*SuperAdmin, error)
	GetAllSuperAdmins(offset, limit int) ([]SuperAdmin, int64, error)
	UpdateSuperAdmin(superAdmin *SuperAdmin) error
	DeleteSuperAdmin(id uuid.UUID) error

	// User operations (for creating base user)
	CreateUser(u *user.User) error
	GetUserByID(id uuid.UUID) (*user.User, error)
	GetUserByEmail(email string) (*user.User, error)
	UpdateUser(u *user.User) error
	DeleteUser(id uuid.UUID) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository() Repository {
	return &repository{db: database.DB}
}

// Admin operations

func (r *repository) CreateAdmin(admin *Admin) error {
	return r.db.Create(admin).Error
}

func (r *repository) GetAdminByID(id uuid.UUID) (*Admin, error) {
	var admin Admin
	err := r.db.Where("id = ?", id).First(&admin).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAdminNotFound
	}
	return &admin, err
}

func (r *repository) GetAdminByUserID(userID uuid.UUID) (*Admin, error) {
	var admin Admin
	err := r.db.Where("user_id = ?", userID).First(&admin).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAdminNotFound
	}
	return &admin, err
}

func (r *repository) GetAllAdmins(offset, limit int) ([]Admin, int64, error) {
	var admins []Admin
	var total int64

	r.db.Model(&Admin{}).Count(&total)
	err := r.db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&admins).Error
	return admins, total, err
}

func (r *repository) UpdateAdmin(admin *Admin) error {
	return r.db.Save(admin).Error
}

func (r *repository) DeleteAdmin(id uuid.UUID) error {
	return r.db.Delete(&Admin{}, "id = ?", id).Error
}

// SuperAdmin operations

func (r *repository) CreateSuperAdmin(superAdmin *SuperAdmin) error {
	return r.db.Create(superAdmin).Error
}

func (r *repository) GetSuperAdminByID(id uuid.UUID) (*SuperAdmin, error) {
	var superAdmin SuperAdmin
	err := r.db.Where("id = ?", id).First(&superAdmin).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrSuperAdminNotFound
	}
	return &superAdmin, err
}

func (r *repository) GetSuperAdminByUserID(userID uuid.UUID) (*SuperAdmin, error) {
	var superAdmin SuperAdmin
	err := r.db.Where("user_id = ?", userID).First(&superAdmin).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrSuperAdminNotFound
	}
	return &superAdmin, err
}

func (r *repository) GetAllSuperAdmins(offset, limit int) ([]SuperAdmin, int64, error) {
	var superAdmins []SuperAdmin
	var total int64

	r.db.Model(&SuperAdmin{}).Count(&total)
	err := r.db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&superAdmins).Error
	return superAdmins, total, err
}

func (r *repository) UpdateSuperAdmin(superAdmin *SuperAdmin) error {
	return r.db.Save(superAdmin).Error
}

func (r *repository) DeleteSuperAdmin(id uuid.UUID) error {
	return r.db.Delete(&SuperAdmin{}, "id = ?", id).Error
}

// User operations

func (r *repository) CreateUser(u *user.User) error {
	return r.db.Create(u).Error
}

func (r *repository) GetUserByID(id uuid.UUID) (*user.User, error) {
	var u user.User
	err := r.db.Where("id = ?", id).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("user not found")
	}
	return &u, err
}

func (r *repository) GetUserByEmail(email string) (*user.User, error) {
	var u user.User
	err := r.db.Where("email = ?", email).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &u, err
}

func (r *repository) UpdateUser(u *user.User) error {
	return r.db.Save(u).Error
}

func (r *repository) DeleteUser(id uuid.UUID) error {
	return r.db.Delete(&user.User{}, "id = ?", id).Error
}
