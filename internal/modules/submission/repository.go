package submission

import (
	"education_platform_gin/internal/pkg/database"

	"github.com/google/uuid"
)

type Repository interface {
	Create(submission *AssignmentSubmission) error
	GetByID(id uuid.UUID) (*AssignmentSubmission, error)
	GetByAssignment(assignmentID uuid.UUID, page, limit int) ([]AssignmentSubmission, int64, error)
	GetByLearner(learnerID uuid.UUID, page, limit int) ([]AssignmentSubmission, int64, error)
	GetByAssignmentAndLearner(assignmentID, learnerID uuid.UUID) ([]AssignmentSubmission, error)
	Update(submission *AssignmentSubmission) error
	Delete(id uuid.UUID) error
	CountByAssignmentAndLearner(assignmentID, learnerID uuid.UUID) (int64, error)
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

func (r *repository) Create(submission *AssignmentSubmission) error {
	return database.DB.Create(submission).Error
}

func (r *repository) GetByID(id uuid.UUID) (*AssignmentSubmission, error) {
	var submission AssignmentSubmission
	err := database.DB.First(&submission, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &submission, nil
}

func (r *repository) GetByAssignment(assignmentID uuid.UUID, page, limit int) ([]AssignmentSubmission, int64, error) {
	var submissions []AssignmentSubmission
	var total int64

	offset := (page - 1) * limit

	database.DB.Model(&AssignmentSubmission{}).
		Where("assignment_id = ?", assignmentID).
		Count(&total)

	err := database.DB.Where("assignment_id = ?", assignmentID).
		Order("submitted_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&submissions).Error

	return submissions, total, err
}

func (r *repository) GetByLearner(learnerID uuid.UUID, page, limit int) ([]AssignmentSubmission, int64, error) {
	var submissions []AssignmentSubmission
	var total int64

	offset := (page - 1) * limit

	database.DB.Model(&AssignmentSubmission{}).
		Where("learner_id = ?", learnerID).
		Count(&total)

	err := database.DB.Where("learner_id = ?", learnerID).
		Order("submitted_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&submissions).Error

	return submissions, total, err
}

func (r *repository) GetByAssignmentAndLearner(assignmentID, learnerID uuid.UUID) ([]AssignmentSubmission, error) {
	var submissions []AssignmentSubmission
	err := database.DB.Where("assignment_id = ? AND learner_id = ?", assignmentID, learnerID).
		Order("attempt_number DESC").
		Find(&submissions).Error
	return submissions, err
}

func (r *repository) Update(submission *AssignmentSubmission) error {
	return database.DB.Save(submission).Error
}

func (r *repository) Delete(id uuid.UUID) error {
	return database.DB.Delete(&AssignmentSubmission{}, "id = ?", id).Error
}

func (r *repository) CountByAssignmentAndLearner(assignmentID, learnerID uuid.UUID) (int64, error) {
	var count int64
	err := database.DB.Model(&AssignmentSubmission{}).
		Where("assignment_id = ? AND learner_id = ?", assignmentID, learnerID).
		Count(&count).Error
	return count, err
}
