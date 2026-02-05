package question

import (
	"education_platform_gin/internal/pkg/database"

	"github.com/google/uuid"
)

type Repository interface {
	Create(question *Question) error
	GetByID(id uuid.UUID) (*Question, error)
	GetByQuiz(quizID uuid.UUID) ([]Question, error)
	Update(question *Question) error
	Delete(id uuid.UUID) error
	UpdatePosition(id uuid.UUID, position int) error
	CountByQuiz(quizID uuid.UUID) (int64, error)
	GetTotalPointsByQuiz(quizID uuid.UUID) (int, error)
	BulkCreate(questions []Question) error
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

func (r *repository) Create(question *Question) error {
	return database.DB.Create(question).Error
}

func (r *repository) GetByID(id uuid.UUID) (*Question, error) {
	var question Question
	err := database.DB.First(&question, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &question, nil
}

func (r *repository) GetByQuiz(quizID uuid.UUID) ([]Question, error) {
	var questions []Question
	err := database.DB.Where("quiz_id = ?", quizID).
		Order("position ASC, created_at ASC").
		Find(&questions).Error
	return questions, err
}

func (r *repository) Update(question *Question) error {
	return database.DB.Save(question).Error
}

func (r *repository) Delete(id uuid.UUID) error {
	return database.DB.Delete(&Question{}, "id = ?", id).Error
}

func (r *repository) UpdatePosition(id uuid.UUID, position int) error {
	return database.DB.Model(&Question{}).
		Where("id = ?", id).
		Update("position", position).Error
}

func (r *repository) CountByQuiz(quizID uuid.UUID) (int64, error) {
	var count int64
	err := database.DB.Model(&Question{}).Where("quiz_id = ?", quizID).Count(&count).Error
	return count, err
}

func (r *repository) GetTotalPointsByQuiz(quizID uuid.UUID) (int, error) {
	var total int
	err := database.DB.Model(&Question{}).
		Where("quiz_id = ?", quizID).
		Select("COALESCE(SUM(points), 0)").
		Scan(&total).Error
	return total, err
}

func (r *repository) BulkCreate(questions []Question) error {
	return database.DB.Create(&questions).Error
}
