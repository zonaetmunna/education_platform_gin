package course

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	// Course operations
	Create(instructorID uuid.UUID, req *CreateCourseRequest) (*CourseResponse, error)
	GetByID(id uuid.UUID) (*CourseResponse, error)
	GetBySlug(slug string) (*CourseResponse, error)
	GetAll(filter *CourseFilterQuery) (*PaginatedCoursesResponse, error)
	GetPublished(filter *CourseFilterQuery) (*PaginatedCoursesResponse, error)
	GetByInstructor(instructorID uuid.UUID, page, limit int) (*PaginatedCoursesResponse, error)
	Update(id uuid.UUID, instructorID uuid.UUID, req *UpdateCourseRequest) (*CourseResponse, error)
	UpdateStatus(id uuid.UUID, instructorID uuid.UUID, status string) (*CourseResponse, error)
	Delete(id uuid.UUID, instructorID uuid.UUID) error

	// Enrollment operations
	Enroll(courseID, learnerID uuid.UUID) (*EnrollmentResponse, error)
	Unenroll(courseID, learnerID uuid.UUID) error
	GetEnrollment(courseID, learnerID uuid.UUID) (*EnrollmentResponse, error)
	GetMyEnrollments(learnerID uuid.UUID, page, limit int) (*PaginatedEnrollmentsResponse, error)
	GetCourseEnrollments(courseID uuid.UUID, page, limit int) (*PaginatedEnrollmentsResponse, error)
	UpdateProgress(courseID, learnerID uuid.UUID, req *UpdateProgressRequest) (*EnrollmentResponse, error)
	IsEnrolled(courseID, learnerID uuid.UUID) (bool, error)
}

type service struct {
	repo Repository
}

func NewService() Service {
	return &service{repo: NewRepository()}
}

// Course operations

func (s *service) Create(instructorID uuid.UUID, req *CreateCourseRequest) (*CourseResponse, error) {
	// Generate slug from title
	slug := s.generateSlug(req.Title)

	// Check if slug exists
	_, err := s.repo.GetBySlug(slug)
	if err == nil {
		slug = slug + "-" + uuid.New().String()[:8]
	}

	// Convert arrays to JSON
	tagsJSON, _ := json.Marshal(req.Tags)
	requirementsJSON, _ := json.Marshal(req.Requirements)
	whatYouLearnJSON, _ := json.Marshal(req.WhatYouLearn)

	level := CourseLevel(req.Level)
	if level == "" {
		level = LevelBeginner
	}

	course := &Course{
		InstructorID:     instructorID,
		Title:            req.Title,
		Slug:             slug,
		Description:      req.Description,
		ShortDescription: req.ShortDescription,
		Thumbnail:        req.Thumbnail,
		PreviewVideo:     req.PreviewVideo,
		Price:            req.Price,
		DiscountPrice:    req.DiscountPrice,
		Currency:         req.Currency,
		Language:         req.Language,
		Level:            level,
		Status:           StatusDraft,
		Category:         req.Category,
		Tags:             string(tagsJSON),
		Requirements:     string(requirementsJSON),
		WhatYouLearn:     string(whatYouLearnJSON),
	}

	if course.Currency == "" {
		course.Currency = "USD"
	}
	if course.Language == "" {
		course.Language = "English"
	}

	if err := s.repo.Create(course); err != nil {
		return nil, err
	}

	return s.toCourseResponse(course), nil
}

func (s *service) GetByID(id uuid.UUID) (*CourseResponse, error) {
	course, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	return s.toCourseResponse(course), nil
}

func (s *service) GetBySlug(slug string) (*CourseResponse, error) {
	course, err := s.repo.GetBySlug(slug)
	if err != nil {
		return nil, err
	}
	return s.toCourseResponse(course), nil
}

func (s *service) GetAll(filter *CourseFilterQuery) (*PaginatedCoursesResponse, error) {
	if filter == nil {
		filter = &CourseFilterQuery{Page: 1, Limit: 10}
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 10
	}

	courses, total, err := s.repo.GetAll(filter)
	if err != nil {
		return nil, err
	}

	return s.toPaginatedResponse(courses, total, filter.Page, filter.Limit), nil
}

func (s *service) GetPublished(filter *CourseFilterQuery) (*PaginatedCoursesResponse, error) {
	if filter == nil {
		filter = &CourseFilterQuery{Page: 1, Limit: 10}
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 10
	}

	courses, total, err := s.repo.GetPublished(filter)
	if err != nil {
		return nil, err
	}

	return s.toPaginatedResponse(courses, total, filter.Page, filter.Limit), nil
}

func (s *service) GetByInstructor(instructorID uuid.UUID, page, limit int) (*PaginatedCoursesResponse, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	courses, total, err := s.repo.GetByInstructorID(instructorID, offset, limit)
	if err != nil {
		return nil, err
	}

	return s.toPaginatedResponse(courses, total, page, limit), nil
}

func (s *service) Update(id uuid.UUID, instructorID uuid.UUID, req *UpdateCourseRequest) (*CourseResponse, error) {
	course, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Verify ownership
	if course.InstructorID != instructorID {
		return nil, ErrCourseNotFound
	}

	// Update fields
	if req.Title != "" {
		course.Title = req.Title
		course.Slug = s.generateSlug(req.Title)
	}
	if req.Description != "" {
		course.Description = req.Description
	}
	if req.ShortDescription != "" {
		course.ShortDescription = req.ShortDescription
	}
	if req.Thumbnail != "" {
		course.Thumbnail = req.Thumbnail
	}
	if req.PreviewVideo != "" {
		course.PreviewVideo = req.PreviewVideo
	}
	if req.Price != nil {
		course.Price = *req.Price
	}
	if req.DiscountPrice != nil {
		course.DiscountPrice = req.DiscountPrice
	}
	if req.Currency != "" {
		course.Currency = req.Currency
	}
	if req.Language != "" {
		course.Language = req.Language
	}
	if req.Level != "" {
		course.Level = CourseLevel(req.Level)
	}
	if req.Category != "" {
		course.Category = req.Category
	}
	if req.Tags != nil {
		tagsJSON, _ := json.Marshal(req.Tags)
		course.Tags = string(tagsJSON)
	}
	if req.Requirements != nil {
		requirementsJSON, _ := json.Marshal(req.Requirements)
		course.Requirements = string(requirementsJSON)
	}
	if req.WhatYouLearn != nil {
		whatYouLearnJSON, _ := json.Marshal(req.WhatYouLearn)
		course.WhatYouLearn = string(whatYouLearnJSON)
	}

	if err := s.repo.Update(course); err != nil {
		return nil, err
	}

	return s.toCourseResponse(course), nil
}

func (s *service) UpdateStatus(id uuid.UUID, instructorID uuid.UUID, status string) (*CourseResponse, error) {
	course, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Verify ownership
	if course.InstructorID != instructorID {
		return nil, ErrCourseNotFound
	}

	course.Status = CourseStatus(status)
	if status == string(StatusPublished) && course.PublishedAt == nil {
		now := time.Now()
		course.PublishedAt = &now
	}

	if err := s.repo.Update(course); err != nil {
		return nil, err
	}

	return s.toCourseResponse(course), nil
}

func (s *service) Delete(id uuid.UUID, instructorID uuid.UUID) error {
	course, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	// Verify ownership
	if course.InstructorID != instructorID {
		return ErrCourseNotFound
	}

	return s.repo.Delete(id)
}

// Enrollment operations

func (s *service) Enroll(courseID, learnerID uuid.UUID) (*EnrollmentResponse, error) {
	// Check if course exists and is published
	course, err := s.repo.GetByID(courseID)
	if err != nil {
		return nil, err
	}
	if course.Status != StatusPublished {
		return nil, ErrCourseNotFound
	}

	// Check if already enrolled
	enrolled, _ := s.repo.IsEnrolled(courseID, learnerID)
	if enrolled {
		return nil, ErrAlreadyEnrolled
	}

	enrollment := &CourseEnrollment{
		CourseID:  courseID,
		LearnerID: learnerID,
	}

	if err := s.repo.CreateEnrollment(enrollment); err != nil {
		return nil, err
	}

	// Increment enrollment count
	s.repo.IncrementEnrollmentCount(courseID)

	return s.toEnrollmentResponse(enrollment, course.Title), nil
}

func (s *service) Unenroll(courseID, learnerID uuid.UUID) error {
	enrollment, err := s.repo.GetEnrollment(courseID, learnerID)
	if err != nil {
		return err
	}

	if err := s.repo.DeleteEnrollment(enrollment.ID); err != nil {
		return err
	}

	// Decrement enrollment count
	s.repo.DecrementEnrollmentCount(courseID)

	return nil
}

func (s *service) GetEnrollment(courseID, learnerID uuid.UUID) (*EnrollmentResponse, error) {
	enrollment, err := s.repo.GetEnrollment(courseID, learnerID)
	if err != nil {
		return nil, err
	}

	course, _ := s.repo.GetByID(courseID)
	courseTitle := ""
	if course != nil {
		courseTitle = course.Title
	}

	return s.toEnrollmentResponse(enrollment, courseTitle), nil
}

func (s *service) GetMyEnrollments(learnerID uuid.UUID, page, limit int) (*PaginatedEnrollmentsResponse, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	enrollments, total, err := s.repo.GetEnrollmentsByLearner(learnerID, offset, limit)
	if err != nil {
		return nil, err
	}

	var responses []EnrollmentResponse
	for _, e := range enrollments {
		course, _ := s.repo.GetByID(e.CourseID)
		courseTitle := ""
		if course != nil {
			courseTitle = course.Title
		}
		responses = append(responses, *s.toEnrollmentResponse(&e, courseTitle))
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &PaginatedEnrollmentsResponse{
		Enrollments: responses,
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
	}, nil
}

func (s *service) GetCourseEnrollments(courseID uuid.UUID, page, limit int) (*PaginatedEnrollmentsResponse, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	enrollments, total, err := s.repo.GetEnrollmentsByCourse(courseID, offset, limit)
	if err != nil {
		return nil, err
	}

	course, _ := s.repo.GetByID(courseID)
	courseTitle := ""
	if course != nil {
		courseTitle = course.Title
	}

	var responses []EnrollmentResponse
	for _, e := range enrollments {
		responses = append(responses, *s.toEnrollmentResponse(&e, courseTitle))
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &PaginatedEnrollmentsResponse{
		Enrollments: responses,
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
	}, nil
}

func (s *service) UpdateProgress(courseID, learnerID uuid.UUID, req *UpdateProgressRequest) (*EnrollmentResponse, error) {
	enrollment, err := s.repo.GetEnrollment(courseID, learnerID)
	if err != nil {
		return nil, err
	}

	enrollment.Progress = req.Progress
	now := time.Now()
	enrollment.LastAccessAt = &now

	if req.IsCompleted || req.Progress >= 100 {
		enrollment.IsCompleted = true
		enrollment.CompletedAt = &now
	}

	if err := s.repo.UpdateEnrollment(enrollment); err != nil {
		return nil, err
	}

	course, _ := s.repo.GetByID(courseID)
	courseTitle := ""
	if course != nil {
		courseTitle = course.Title
	}

	return s.toEnrollmentResponse(enrollment, courseTitle), nil
}

func (s *service) IsEnrolled(courseID, learnerID uuid.UUID) (bool, error) {
	return s.repo.IsEnrolled(courseID, learnerID)
}

// Helper functions

func (s *service) generateSlug(title string) string {
	// Convert to lowercase
	slug := strings.ToLower(title)
	// Replace spaces with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")
	// Remove special characters
	reg := regexp.MustCompile("[^a-z0-9-]")
	slug = reg.ReplaceAllString(slug, "")
	// Remove multiple consecutive hyphens
	reg = regexp.MustCompile("-+")
	slug = reg.ReplaceAllString(slug, "-")
	// Trim hyphens from start and end
	slug = strings.Trim(slug, "-")
	return slug
}

func (s *service) toCourseResponse(course *Course) *CourseResponse {
	var tags, requirements, whatYouLearn []string
	json.Unmarshal([]byte(course.Tags), &tags)
	json.Unmarshal([]byte(course.Requirements), &requirements)
	json.Unmarshal([]byte(course.WhatYouLearn), &whatYouLearn)

	return &CourseResponse{
		ID:               course.ID,
		InstructorID:     course.InstructorID,
		Title:            course.Title,
		Slug:             course.Slug,
		Description:      course.Description,
		ShortDescription: course.ShortDescription,
		Thumbnail:        course.Thumbnail,
		PreviewVideo:     course.PreviewVideo,
		Price:            course.Price,
		DiscountPrice:    course.DiscountPrice,
		Currency:         course.Currency,
		Language:         course.Language,
		Level:            course.Level,
		Status:           course.Status,
		Category:         course.Category,
		Tags:             tags,
		Requirements:     requirements,
		WhatYouLearn:     whatYouLearn,
		Duration:         course.Duration,
		TotalLessons:     course.TotalLessons,
		TotalSections:    course.TotalSections,
		TotalEnrolled:    course.TotalEnrolled,
		Rating:           course.Rating,
		TotalReviews:     course.TotalReviews,
		IsFeatured:       course.IsFeatured,
		PublishedAt:      course.PublishedAt,
		CreatedAt:        course.CreatedAt,
		UpdatedAt:        course.UpdatedAt,
	}
}

func (s *service) toCourseListResponse(course *Course) CourseListResponse {
	return CourseListResponse{
		ID:               course.ID,
		InstructorID:     course.InstructorID,
		Title:            course.Title,
		Slug:             course.Slug,
		ShortDescription: course.ShortDescription,
		Thumbnail:        course.Thumbnail,
		Price:            course.Price,
		DiscountPrice:    course.DiscountPrice,
		Currency:         course.Currency,
		Level:            course.Level,
		Category:         course.Category,
		Duration:         course.Duration,
		TotalLessons:     course.TotalLessons,
		TotalEnrolled:    course.TotalEnrolled,
		Rating:           course.Rating,
		TotalReviews:     course.TotalReviews,
		IsFeatured:       course.IsFeatured,
	}
}

func (s *service) toPaginatedResponse(courses []Course, total int64, page, limit int) *PaginatedCoursesResponse {
	var responses []CourseListResponse
	for _, c := range courses {
		responses = append(responses, s.toCourseListResponse(&c))
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &PaginatedCoursesResponse{
		Courses:    responses,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}
}

func (s *service) toEnrollmentResponse(e *CourseEnrollment, courseTitle string) *EnrollmentResponse {
	return &EnrollmentResponse{
		ID:           e.ID,
		CourseID:     e.CourseID,
		CourseTitle:  courseTitle,
		LearnerID:    e.LearnerID,
		Progress:     e.Progress,
		IsCompleted:  e.IsCompleted,
		CompletedAt:  e.CompletedAt,
		LastAccessAt: e.LastAccessAt,
		EnrolledAt:   e.EnrolledAt,
	}
}
