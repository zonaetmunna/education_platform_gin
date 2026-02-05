package learner

import (
	"errors"

	"education_platform_gin/internal/modules/user"
	"education_platform_gin/internal/pkg/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrLearnerNotFound = errors.New("learner not found")
)

type Repository interface {
	// Learner operations
	Create(learner *Learner) error
	GetByID(id uuid.UUID) (*Learner, error)
	GetByUserID(userID uuid.UUID) (*Learner, error)
	GetAll(offset, limit int) ([]Learner, int64, error)
	Update(learner *Learner) error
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

func (r *repository) Create(learner *Learner) error {
	return r.db.Create(learner).Error
}

func (r *repository) GetByID(id uuid.UUID) (*Learner, error) {
	var learner Learner
	err := r.db.Where("id = ?", id).First(&learner).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrLearnerNotFound
	}
	return &learner, err
}

func (r *repository) GetByUserID(userID uuid.UUID) (*Learner, error) {
	var learner Learner
	err := r.db.Where("user_id = ?", userID).First(&learner).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrLearnerNotFound
	}
	return &learner, err
}

func (r *repository) GetAll(offset, limit int) ([]Learner, int64, error) {
	var learners []Learner
	var total int64

	r.db.Model(&Learner{}).Count(&total)
	err := r.db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&learners).Error
	return learners, total, err
}

func (r *repository) Update(learner *Learner) error {
	return r.db.Save(learner).Error
}

func (r *repository) Delete(id uuid.UUID) error {
	return r.db.Delete(&Learner{}, "id = ?", id).Error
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
