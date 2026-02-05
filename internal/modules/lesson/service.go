package lesson

import (
	"errors"

	"github.com/google/uuid"
)

var (
	ErrLessonNotFound = errors.New("lesson not found")
)

type Service interface {
	// Lesson
	CreateLesson(req *CreateLessonRequest) (*LessonResponse, error)
	GetLessonByID(id uuid.UUID) (*LessonResponse, error)
	GetLessonsBySection(sectionID uuid.UUID) ([]LessonResponse, error)
	GetLessonsByCourse(courseID uuid.UUID) ([]LessonResponse, error)
	UpdateLesson(id uuid.UUID, req *UpdateLessonRequest) (*LessonResponse, error)
	DeleteLesson(id uuid.UUID) error

	// Note: Reorder methods removed - use curriculum module for reordering items
	// Note: Progress methods removed - use progress module instead
}

type service struct {
	repo Repository
}

func NewService() Service {
	return &service{repo: NewRepository()}
}

// Lesson methods

func (s *service) CreateLesson(req *CreateLessonRequest) (*LessonResponse, error) {
	lesson := &Lesson{
		SectionID:   req.SectionID,
		CourseID:    req.CourseID,
		Title:       req.Title,
		Description: req.Description,
		ContentType: req.ContentType,
		ContentURL:  req.ContentURL,
		Content:     req.Content,
		Duration:    req.Duration,
		Position:    req.Position,
		IsPreview:   req.IsPreview,
		IsMandatory: req.IsMandatory,
		Resources:   req.Resources,
	}

	if lesson.ContentType == "" {
		lesson.ContentType = "video"
	}
	if !req.IsMandatory {
		lesson.IsMandatory = true
	}

	if err := s.repo.Create(lesson); err != nil {
		return nil, err
	}

	return s.toResponse(lesson), nil
}

func (s *service) GetLessonByID(id uuid.UUID) (*LessonResponse, error) {
	lesson, err := s.repo.GetByID(id)
	if err != nil {
		return nil, ErrLessonNotFound
	}
	return s.toResponse(lesson), nil
}

func (s *service) GetLessonsBySection(sectionID uuid.UUID) ([]LessonResponse, error) {
	lessons, err := s.repo.GetBySection(sectionID)
	if err != nil {
		return nil, err
	}

	responses := make([]LessonResponse, len(lessons))
	for i, lesson := range lessons {
		responses[i] = *s.toResponse(&lesson)
	}

	return responses, nil
}

func (s *service) GetLessonsByCourse(courseID uuid.UUID) ([]LessonResponse, error) {
	lessons, err := s.repo.GetByCourse(courseID)
	if err != nil {
		return nil, err
	}

	responses := make([]LessonResponse, len(lessons))
	for i, lesson := range lessons {
		responses[i] = *s.toResponse(&lesson)
	}

	return responses, nil
}

func (s *service) UpdateLesson(id uuid.UUID, req *UpdateLessonRequest) (*LessonResponse, error) {
	lesson, err := s.repo.GetByID(id)
	if err != nil {
		return nil, ErrLessonNotFound
	}

	if req.Title != nil {
		lesson.Title = *req.Title
	}
	if req.Description != nil {
		lesson.Description = *req.Description
	}
	if req.ContentType != nil {
		lesson.ContentType = *req.ContentType
	}
	if req.ContentURL != nil {
		lesson.ContentURL = *req.ContentURL
	}
	if req.Content != nil {
		lesson.Content = *req.Content
	}
	if req.Duration != nil {
		lesson.Duration = *req.Duration
	}
	if req.Position != nil {
		lesson.Position = *req.Position
	}
	if req.IsPreview != nil {
		lesson.IsPreview = *req.IsPreview
	}
	if req.IsPublished != nil {
		lesson.IsPublished = *req.IsPublished
	}
	if req.IsMandatory != nil {
		lesson.IsMandatory = *req.IsMandatory
	}
	if req.Resources != nil {
		lesson.Resources = *req.Resources
	}

	if err := s.repo.Update(lesson); err != nil {
		return nil, err
	}

	return s.toResponse(lesson), nil
}

func (s *service) DeleteLesson(id uuid.UUID) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return ErrLessonNotFound
	}
	return s.repo.Delete(id)
}

// Helper methods

func (s *service) toResponse(lesson *Lesson) *LessonResponse {
	return &LessonResponse{
		ID:          lesson.ID,
		SectionID:   lesson.SectionID,
		CourseID:    lesson.CourseID,
		Title:       lesson.Title,
		Description: lesson.Description,
		ContentType: lesson.ContentType,
		ContentURL:  lesson.ContentURL,
		Content:     lesson.Content,
		Duration:    lesson.Duration,
		Position:    lesson.Position,
		IsPreview:   lesson.IsPreview,
		IsPublished: lesson.IsPublished,
		IsMandatory: lesson.IsMandatory,
		Resources:   lesson.Resources,
		CreatedAt:   lesson.CreatedAt,
		UpdatedAt:   lesson.UpdatedAt,
	}
}
