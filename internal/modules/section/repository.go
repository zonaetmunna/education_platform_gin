package section

import (
	"education_platform_gin/internal/pkg/database"

	"github.com/google/uuid"
)

type Repository interface {
	Create(section *Section) error
	GetByID(id uuid.UUID) (*Section, error)
	GetByCourse(courseID uuid.UUID) ([]Section, error)
	Update(section *Section) error
	Delete(id uuid.UUID) error

	// Note: Position/reorder methods removed - use curriculum module for ordering
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

func (r *repository) Create(section *Section) error {
	return database.DB.Create(section).Error
}

func (r *repository) GetByID(id uuid.UUID) (*Section, error) {
	var section Section
	err := database.DB.First(&section, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &section, nil
}

func (r *repository) GetByCourse(courseID uuid.UUID) ([]Section, error) {
	var sections []Section
	err := database.DB.Where("course_id = ?", courseID).
		Order("position ASC, created_at ASC").
		Find(&sections).Error
	return sections, err
}

func (r *repository) Update(section *Section) error {
	return database.DB.Save(section).Error
}

func (r *repository) Delete(id uuid.UUID) error {
	return database.DB.Delete(&Section{}, "id = ?", id).Error
}
