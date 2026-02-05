package assignment

import (
	"errors"

	"education_platform_gin/internal/pkg/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrAssignmentNotFound = errors.New("assignment not found")
	ErrSubmissionNotFound = errors.New("submission not found")
	ErrMaxAttemptsReached = errors.New("maximum attempts reached")
)

type Repository interface {
	// Assignment operations
	Create(assignment *Assignment) error
	GetByID(id uuid.UUID) (*Assignment, error)
	GetByCourse(courseID uuid.UUID, offset, limit int) ([]Assignment, int64, error)
	GetBySection(sectionID uuid.UUID) ([]Assignment, error)
	GetByLesson(lessonID uuid.UUID) ([]Assignment, error)
	Update(assignment *Assignment) error
	Delete(id uuid.UUID) error

	// Submission operations
	CreateSubmission(submission *AssignmentSubmission) error
	GetSubmissionByID(id uuid.UUID) (*AssignmentSubmission, error)
	GetSubmissionsByAssignment(assignmentID uuid.UUID, offset, limit int) ([]AssignmentSubmission, int64, error)
	GetSubmissionsByLearner(learnerID uuid.UUID, offset, limit int) ([]AssignmentSubmission, int64, error)
	GetLatestSubmission(assignmentID, learnerID uuid.UUID) (*AssignmentSubmission, error)
	GetSubmissionCount(assignmentID, learnerID uuid.UUID) (int64, error)
	UpdateSubmission(submission *AssignmentSubmission) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository() Repository {
	return &repository{db: database.DB}
}

// Assignment operations

func (r *repository) Create(assignment *Assignment) error {
	return r.db.Create(assignment).Error
}

func (r *repository) GetByID(id uuid.UUID) (*Assignment, error) {
	var assignment Assignment
	err := r.db.Where("id = ?", id).First(&assignment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAssignmentNotFound
	}
	return &assignment, err
}

func (r *repository) GetByCourse(courseID uuid.UUID, offset, limit int) ([]Assignment, int64, error) {
	var assignments []Assignment
	var total int64

	r.db.Model(&Assignment{}).Where("course_id = ?", courseID).Count(&total)
	err := r.db.Where("course_id = ?", courseID).
		Order("position ASC").Offset(offset).Limit(limit).Find(&assignments).Error

	return assignments, total, err
}

func (r *repository) GetBySection(sectionID uuid.UUID) ([]Assignment, error) {
	var assignments []Assignment
	err := r.db.Where("section_id = ?", sectionID).Order("position ASC").Find(&assignments).Error
	return assignments, err
}

func (r *repository) GetByLesson(lessonID uuid.UUID) ([]Assignment, error) {
	var assignments []Assignment
	err := r.db.Where("lesson_id = ?", lessonID).Order("position ASC").Find(&assignments).Error
	return assignments, err
}

func (r *repository) Update(assignment *Assignment) error {
	return r.db.Save(assignment).Error
}

func (r *repository) Delete(id uuid.UUID) error {
	return r.db.Delete(&Assignment{}, "id = ?", id).Error
}

// Submission operations

func (r *repository) CreateSubmission(submission *AssignmentSubmission) error {
	return r.db.Create(submission).Error
}

func (r *repository) GetSubmissionByID(id uuid.UUID) (*AssignmentSubmission, error) {
	var submission AssignmentSubmission
	err := r.db.Where("id = ?", id).First(&submission).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrSubmissionNotFound
	}
	return &submission, err
}

func (r *repository) GetSubmissionsByAssignment(assignmentID uuid.UUID, offset, limit int) ([]AssignmentSubmission, int64, error) {
	var submissions []AssignmentSubmission
	var total int64

	r.db.Model(&AssignmentSubmission{}).Where("assignment_id = ?", assignmentID).Count(&total)
	err := r.db.Where("assignment_id = ?", assignmentID).
		Order("submitted_at DESC").Offset(offset).Limit(limit).Find(&submissions).Error

	return submissions, total, err
}

func (r *repository) GetSubmissionsByLearner(learnerID uuid.UUID, offset, limit int) ([]AssignmentSubmission, int64, error) {
	var submissions []AssignmentSubmission
	var total int64

	r.db.Model(&AssignmentSubmission{}).Where("learner_id = ?", learnerID).Count(&total)
	err := r.db.Where("learner_id = ?", learnerID).
		Order("submitted_at DESC").Offset(offset).Limit(limit).Find(&submissions).Error

	return submissions, total, err
}

func (r *repository) GetLatestSubmission(assignmentID, learnerID uuid.UUID) (*AssignmentSubmission, error) {
	var submission AssignmentSubmission
	err := r.db.Where("assignment_id = ? AND learner_id = ?", assignmentID, learnerID).
		Order("attempt_number DESC").First(&submission).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrSubmissionNotFound
	}
	return &submission, err
}

func (r *repository) GetSubmissionCount(assignmentID, learnerID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&AssignmentSubmission{}).
		Where("assignment_id = ? AND learner_id = ?", assignmentID, learnerID).
		Count(&count).Error
	return count, err
}

func (r *repository) UpdateSubmission(submission *AssignmentSubmission) error {
	return r.db.Save(submission).Error
}
