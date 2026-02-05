package instructor

import (
	"errors"

	"education_platform_gin/internal/modules/user"
	"education_platform_gin/internal/pkg/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrInstructorNotFound = errors.New("instructor not found")
)

type Repository interface {
	// Instructor operations
	Create(instructor *Instructor) error
	GetByID(id uuid.UUID) (*Instructor, error)
	GetByUserID(userID uuid.UUID) (*Instructor, error)
	GetAll(offset, limit int) ([]Instructor, int64, error)
	GetAllVerified(offset, limit int) ([]Instructor, int64, error)
	Update(instructor *Instructor) error
	Delete(id uuid.UUID) error

	// User operations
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

func (r *repository) Create(instructor *Instructor) error {
	return r.db.Create(instructor).Error
}

func (r *repository) GetByID(id uuid.UUID) (*Instructor, error) {
	var instructor Instructor
	err := r.db.Where("id = ?", id).First(&instructor).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInstructorNotFound
	}
	return &instructor, err
}

func (r *repository) GetByUserID(userID uuid.UUID) (*Instructor, error) {
	var instructor Instructor
	err := r.db.Where("user_id = ?", userID).First(&instructor).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInstructorNotFound
	}
	return &instructor, err
}

func (r *repository) GetAll(offset, limit int) ([]Instructor, int64, error) {
	var instructors []Instructor
	var total int64

	r.db.Model(&Instructor{}).Count(&total)
	err := r.db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&instructors).Error
	return instructors, total, err
}

func (r *repository) GetAllVerified(offset, limit int) ([]Instructor, int64, error) {
	var instructors []Instructor
	var total int64

	r.db.Model(&Instructor{}).Where("is_verified = ?", true).Count(&total)
	err := r.db.Where("is_verified = ?", true).Offset(offset).Limit(limit).Order("rating DESC").Find(&instructors).Error
	return instructors, total, err
}

func (r *repository) Update(instructor *Instructor) error {
	return r.db.Save(instructor).Error
}

func (r *repository) Delete(id uuid.UUID) error {
	return r.db.Delete(&Instructor{}, "id = ?", id).Error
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
