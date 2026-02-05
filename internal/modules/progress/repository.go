package progress

import (
	"education_platform_gin/internal/pkg/database"

	"github.com/google/uuid"
)

type Repository interface {
	// Item Progress
	CreateItemProgress(progress *CurriculumItemProgress) error
	GetItemProgress(curriculumItemID, learnerID uuid.UUID) (*CurriculumItemProgress, error)
	GetItemProgressByLearner(learnerID uuid.UUID) ([]CurriculumItemProgress, error)
	UpdateItemProgress(progress *CurriculumItemProgress) error
	DeleteItemProgress(id uuid.UUID) error

	// Course Progress
	CreateCourseProgress(progress *CourseProgress) error
	GetCourseProgress(courseID, learnerID uuid.UUID) (*CourseProgress, error)
	UpdateCourseProgress(progress *CourseProgress) error
	GetAllItemProgressForCourse(courseID, learnerID uuid.UUID) ([]CurriculumItemProgress, error)
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

// Item Progress methods

func (r *repository) CreateItemProgress(progress *CurriculumItemProgress) error {
	return database.DB.Create(progress).Error
}

func (r *repository) GetItemProgress(curriculumItemID, learnerID uuid.UUID) (*CurriculumItemProgress, error) {
	var progress CurriculumItemProgress
	err := database.DB.Where("curriculum_item_id = ? AND learner_id = ?", curriculumItemID, learnerID).
		First(&progress).Error
	if err != nil {
		return nil, err
	}
	return &progress, nil
}

func (r *repository) GetItemProgressByLearner(learnerID uuid.UUID) ([]CurriculumItemProgress, error) {
	var progress []CurriculumItemProgress
	err := database.DB.Where("learner_id = ?", learnerID).
		Order("last_access_at DESC").
		Find(&progress).Error
	return progress, err
}

func (r *repository) UpdateItemProgress(progress *CurriculumItemProgress) error {
	return database.DB.Save(progress).Error
}

func (r *repository) DeleteItemProgress(id uuid.UUID) error {
	return database.DB.Delete(&CurriculumItemProgress{}, "id = ?", id).Error
}

// Course Progress methods

func (r *repository) CreateCourseProgress(progress *CourseProgress) error {
	return database.DB.Create(progress).Error
}

func (r *repository) GetCourseProgress(courseID, learnerID uuid.UUID) (*CourseProgress, error) {
	var progress CourseProgress
	err := database.DB.Where("course_id = ? AND learner_id = ?", courseID, learnerID).
		First(&progress).Error
	if err != nil {
		return nil, err
	}
	return &progress, nil
}

func (r *repository) UpdateCourseProgress(progress *CourseProgress) error {
	return database.DB.Save(progress).Error
}

func (r *repository) GetAllItemProgressForCourse(courseID, learnerID uuid.UUID) ([]CurriculumItemProgress, error) {
	var progress []CurriculumItemProgress
	err := database.DB.Table("curriculum_item_progress").
		Joins("JOIN curriculum_items ON curriculum_items.id = curriculum_item_progress.curriculum_item_id").
		Where("curriculum_items.course_id = ? AND curriculum_item_progress.learner_id = ?", courseID, learnerID).
		Find(&progress).Error
	return progress, err
}
