package section

import (
	"errors"

	"github.com/google/uuid"
)

var (
	ErrSectionNotFound = errors.New("section not found")
)

type Service interface {
	CreateSection(req *CreateSectionRequest) (*SectionResponse, error)
	GetSectionByID(id uuid.UUID) (*SectionResponse, error)
	GetSectionsByCourse(courseID uuid.UUID) ([]SectionResponse, error)
	UpdateSection(id uuid.UUID, req *UpdateSectionRequest) (*SectionResponse, error)
	DeleteSection(id uuid.UUID) error

	// Note: Reorder methods removed - use curriculum module for reordering items
}

type service struct {
	repo Repository
}

func NewService() Service {
	return &service{repo: NewRepository()}
}

func (s *service) CreateSection(req *CreateSectionRequest) (*SectionResponse, error) {
	section := &Section{
		CourseID:    req.CourseID,
		Title:       req.Title,
		Description: req.Description,
		Position:    req.Position,
		Duration:    req.Duration,
	}

	if err := s.repo.Create(section); err != nil {
		return nil, err
	}

	return s.toResponse(section), nil
}

func (s *service) GetSectionByID(id uuid.UUID) (*SectionResponse, error) {
	section, err := s.repo.GetByID(id)
	if err != nil {
		return nil, ErrSectionNotFound
	}
	return s.toResponse(section), nil
}

func (s *service) GetSectionsByCourse(courseID uuid.UUID) ([]SectionResponse, error) {
	sections, err := s.repo.GetByCourse(courseID)
	if err != nil {
		return nil, err
	}

	responses := make([]SectionResponse, len(sections))
	for i, section := range sections {
		responses[i] = *s.toResponse(&section)
	}

	return responses, nil
}

func (s *service) UpdateSection(id uuid.UUID, req *UpdateSectionRequest) (*SectionResponse, error) {
	section, err := s.repo.GetByID(id)
	if err != nil {
		return nil, ErrSectionNotFound
	}

	if req.Title != nil {
		section.Title = *req.Title
	}
	if req.Description != nil {
		section.Description = *req.Description
	}
	if req.Position != nil {
		section.Position = *req.Position
	}
	if req.Duration != nil {
		section.Duration = *req.Duration
	}
	if req.IsPublished != nil {
		section.IsPublished = *req.IsPublished
	}

	if err := s.repo.Update(section); err != nil {
		return nil, err
	}

	return s.toResponse(section), nil
}

func (s *service) DeleteSection(id uuid.UUID) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return ErrSectionNotFound
	}
	return s.repo.Delete(id)
}

func (s *service) toResponse(section *Section) *SectionResponse {
	return &SectionResponse{
		ID:          section.ID,
		CourseID:    section.CourseID,
		Title:       section.Title,
		Description: section.Description,
		Position:    section.Position,
		Duration:    section.Duration,
		IsPublished: section.IsPublished,
		CreatedAt:   section.CreatedAt,
		UpdatedAt:   section.UpdatedAt,
	}
}
