package lesson

import (
	"education_platform_gin/internal/pkg/database"

	"github.com/google/uuid"
)

type Repository interface {
	// Lesson
	Create(lesson *Lesson) error
	GetByID(id uuid.UUID) (*Lesson, error)
	GetBySection(sectionID uuid.UUID) ([]Lesson, error)
	GetByCourse(courseID uuid.UUID) ([]Lesson, error)
	Update(lesson *Lesson) error
	Delete(id uuid.UUID) error

	// Note: Position/reorder methods removed - use curriculum module for ordering
	// Note: Progress methods removed - use progress module instead
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

// Lesson methods

func (r *repository) Create(lesson *Lesson) error {
	return database.DB.Create(lesson).Error
}

func (r *repository) GetByID(id uuid.UUID) (*Lesson, error) {
	var lesson Lesson
	err := database.DB.First(&lesson, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &lesson, nil
}

func (r *repository) GetBySection(sectionID uuid.UUID) ([]Lesson, error) {
	var lessons []Lesson
	err := database.DB.Where("section_id = ?", sectionID).
		Order("position ASC, created_at ASC").
		Find(&lessons).Error
	return lessons, err
}

func (r *repository) GetByCourse(courseID uuid.UUID) ([]Lesson, error) {
	var lessons []Lesson
	err := database.DB.Where("course_id = ?", courseID).
		Order("position ASC, created_at ASC").
		Find(&lessons).Error
	return lessons, err
}

func (r *repository) Update(lesson *Lesson) error {
	return database.DB.Save(lesson).Error
}

func (r *repository) Delete(id uuid.UUID) error {
	return database.DB.Delete(&Lesson{}, "id = ?", id).Error
}
