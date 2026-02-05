package course

import (
	"errors"

	"education_platform_gin/internal/pkg/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrCourseNotFound     = errors.New("course not found")
	ErrEnrollmentNotFound = errors.New("enrollment not found")
	ErrAlreadyEnrolled    = errors.New("already enrolled in this course")
	ErrSlugExists         = errors.New("course slug already exists")
)

type Repository interface {
	// Course operations
	Create(course *Course) error
	GetByID(id uuid.UUID) (*Course, error)
	GetBySlug(slug string) (*Course, error)
	GetAll(filter *CourseFilterQuery) ([]Course, int64, error)
	GetByInstructorID(instructorID uuid.UUID, offset, limit int) ([]Course, int64, error)
	GetPublished(filter *CourseFilterQuery) ([]Course, int64, error)
	Update(course *Course) error
	Delete(id uuid.UUID) error

	// Enrollment operations
	CreateEnrollment(enrollment *CourseEnrollment) error
	GetEnrollment(courseID, learnerID uuid.UUID) (*CourseEnrollment, error)
	GetEnrollmentByID(id uuid.UUID) (*CourseEnrollment, error)
	GetEnrollmentsByCourse(courseID uuid.UUID, offset, limit int) ([]CourseEnrollment, int64, error)
	GetEnrollmentsByLearner(learnerID uuid.UUID, offset, limit int) ([]CourseEnrollment, int64, error)
	UpdateEnrollment(enrollment *CourseEnrollment) error
	DeleteEnrollment(id uuid.UUID) error
	IsEnrolled(courseID, learnerID uuid.UUID) (bool, error)

	// Stats operations
	IncrementEnrollmentCount(courseID uuid.UUID) error
	DecrementEnrollmentCount(courseID uuid.UUID) error
	UpdateCourseStats(courseID uuid.UUID, totalSections, totalLessons, duration int) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository() Repository {
	return &repository{db: database.DB}
}

// Course operations

func (r *repository) Create(course *Course) error {
	return r.db.Create(course).Error
}

func (r *repository) GetByID(id uuid.UUID) (*Course, error) {
	var course Course
	err := r.db.Where("id = ?", id).First(&course).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrCourseNotFound
	}
	return &course, err
}

func (r *repository) GetBySlug(slug string) (*Course, error) {
	var course Course
	err := r.db.Where("slug = ?", slug).First(&course).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrCourseNotFound
	}
	return &course, err
}

func (r *repository) GetAll(filter *CourseFilterQuery) ([]Course, int64, error) {
	var courses []Course
	var total int64

	query := r.db.Model(&Course{})
	query = r.applyFilters(query, filter)

	query.Count(&total)

	offset := 0
	limit := 10
	if filter != nil {
		if filter.Page > 0 && filter.Limit > 0 {
			offset = (filter.Page - 1) * filter.Limit
			limit = filter.Limit
		}
	}

	query = r.applySorting(query, filter)
	err := query.Offset(offset).Limit(limit).Find(&courses).Error

	return courses, total, err
}

func (r *repository) GetByInstructorID(instructorID uuid.UUID, offset, limit int) ([]Course, int64, error) {
	var courses []Course
	var total int64

	r.db.Model(&Course{}).Where("instructor_id = ?", instructorID).Count(&total)
	err := r.db.Where("instructor_id = ?", instructorID).
		Offset(offset).Limit(limit).
		Order("created_at DESC").
		Find(&courses).Error

	return courses, total, err
}

func (r *repository) GetPublished(filter *CourseFilterQuery) ([]Course, int64, error) {
	var courses []Course
	var total int64

	query := r.db.Model(&Course{}).Where("status = ?", StatusPublished)
	query = r.applyFilters(query, filter)

	query.Count(&total)

	offset := 0
	limit := 10
	if filter != nil {
		if filter.Page > 0 && filter.Limit > 0 {
			offset = (filter.Page - 1) * filter.Limit
			limit = filter.Limit
		}
	}

	query = r.applySorting(query, filter)
	err := query.Offset(offset).Limit(limit).Find(&courses).Error

	return courses, total, err
}

func (r *repository) Update(course *Course) error {
	return r.db.Save(course).Error
}

func (r *repository) Delete(id uuid.UUID) error {
	return r.db.Delete(&Course{}, "id = ?", id).Error
}

// Enrollment operations

func (r *repository) CreateEnrollment(enrollment *CourseEnrollment) error {
	return r.db.Create(enrollment).Error
}

func (r *repository) GetEnrollment(courseID, learnerID uuid.UUID) (*CourseEnrollment, error) {
	var enrollment CourseEnrollment
	err := r.db.Where("course_id = ? AND learner_id = ?", courseID, learnerID).First(&enrollment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrEnrollmentNotFound
	}
	return &enrollment, err
}

func (r *repository) GetEnrollmentByID(id uuid.UUID) (*CourseEnrollment, error) {
	var enrollment CourseEnrollment
	err := r.db.Where("id = ?", id).First(&enrollment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrEnrollmentNotFound
	}
	return &enrollment, err
}

func (r *repository) GetEnrollmentsByCourse(courseID uuid.UUID, offset, limit int) ([]CourseEnrollment, int64, error) {
	var enrollments []CourseEnrollment
	var total int64

	r.db.Model(&CourseEnrollment{}).Where("course_id = ?", courseID).Count(&total)
	err := r.db.Where("course_id = ?", courseID).
		Offset(offset).Limit(limit).
		Order("enrolled_at DESC").
		Find(&enrollments).Error

	return enrollments, total, err
}

func (r *repository) GetEnrollmentsByLearner(learnerID uuid.UUID, offset, limit int) ([]CourseEnrollment, int64, error) {
	var enrollments []CourseEnrollment
	var total int64

	r.db.Model(&CourseEnrollment{}).Where("learner_id = ?", learnerID).Count(&total)
	err := r.db.Where("learner_id = ?", learnerID).
		Offset(offset).Limit(limit).
		Order("enrolled_at DESC").
		Find(&enrollments).Error

	return enrollments, total, err
}

func (r *repository) UpdateEnrollment(enrollment *CourseEnrollment) error {
	return r.db.Save(enrollment).Error
}

func (r *repository) DeleteEnrollment(id uuid.UUID) error {
	return r.db.Delete(&CourseEnrollment{}, "id = ?", id).Error
}

func (r *repository) IsEnrolled(courseID, learnerID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.Model(&CourseEnrollment{}).
		Where("course_id = ? AND learner_id = ?", courseID, learnerID).
		Count(&count).Error
	return count > 0, err
}

// Stats operations

func (r *repository) IncrementEnrollmentCount(courseID uuid.UUID) error {
	return r.db.Model(&Course{}).Where("id = ?", courseID).
		UpdateColumn("total_enrolled", gorm.Expr("total_enrolled + ?", 1)).Error
}

func (r *repository) DecrementEnrollmentCount(courseID uuid.UUID) error {
	return r.db.Model(&Course{}).Where("id = ?", courseID).
		UpdateColumn("total_enrolled", gorm.Expr("GREATEST(total_enrolled - 1, 0)")).Error
}

func (r *repository) UpdateCourseStats(courseID uuid.UUID, totalSections, totalLessons, duration int) error {
	return r.db.Model(&Course{}).Where("id = ?", courseID).
		Updates(map[string]interface{}{
			"total_sections": totalSections,
			"total_lessons":  totalLessons,
			"duration":       duration,
		}).Error
}

// Helper functions

func (r *repository) applyFilters(query *gorm.DB, filter *CourseFilterQuery) *gorm.DB {
	if filter == nil {
		return query
	}

	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}
	if filter.Level != "" {
		query = query.Where("level = ?", filter.Level)
	}
	if filter.MinPrice != nil {
		query = query.Where("price >= ?", *filter.MinPrice)
	}
	if filter.MaxPrice != nil {
		query = query.Where("price <= ?", *filter.MaxPrice)
	}
	if filter.IsFree != nil && *filter.IsFree {
		query = query.Where("price = 0")
	}
	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where("title ILIKE ? OR description ILIKE ?", search, search)
	}
	if filter.InstructorID != "" {
		query = query.Where("instructor_id = ?", filter.InstructorID)
	}

	return query
}

func (r *repository) applySorting(query *gorm.DB, filter *CourseFilterQuery) *gorm.DB {
	if filter == nil || filter.SortBy == "" {
		return query.Order("created_at DESC")
	}

	switch filter.SortBy {
	case "newest":
		return query.Order("created_at DESC")
	case "popular":
		return query.Order("total_enrolled DESC")
	case "rating":
		return query.Order("rating DESC")
	case "price":
		return query.Order("price ASC")
	default:
		return query.Order("created_at DESC")
	}
}
