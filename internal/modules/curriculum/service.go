package curriculum

import (
	"education_platform_gin/internal/modules/assignment"
	"education_platform_gin/internal/modules/lesson"
	"education_platform_gin/internal/modules/quiz"
	"education_platform_gin/internal/modules/section"
	"errors"

	"github.com/google/uuid"
)

var (
	ErrCurriculumItemNotFound = errors.New("curriculum item not found")
	ErrItemAlreadyExists      = errors.New("item already exists in curriculum")
)

type Service interface {
	// Curriculum Items
	AddItem(req *AddCurriculumItemRequest) (*CurriculumItemResponse, error)
	GetItemByID(id uuid.UUID) (*CurriculumItemResponse, error)
	GetCurriculum(courseID uuid.UUID) (*FullCurriculumResponse, error)
	UpdateItem(id uuid.UUID, req *UpdateCurriculumItemRequest) (*CurriculumItemResponse, error)
	DeleteItem(id uuid.UUID) error
	ReorderItems(req *ReorderCurriculumItemsRequest) error
}

type service struct {
	repo              Repository
	sectionService    section.Service
	lessonService     lesson.Service
	assignmentService assignment.Service
	quizService       quiz.Service
}

func NewService() Service {
	return &service{
		repo:              NewRepository(),
		sectionService:    section.NewService(),
		lessonService:     lesson.NewService(),
		assignmentService: assignment.NewService(),
		quizService:       quiz.NewService(),
	}
}

func (s *service) AddItem(req *AddCurriculumItemRequest) (*CurriculumItemResponse, error) {
	// Check if item already exists
	exists, err := s.repo.CheckItemExists(req.CourseID, req.ItemType, req.ItemID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrItemAlreadyExists
	}

	item := &CurriculumItem{
		CourseID:    req.CourseID,
		ItemType:    req.ItemType,
		ItemID:      req.ItemID,
		ParentID:    req.ParentID,
		Position:    req.Position,
		IsMandatory: req.IsMandatory,
	}

	if err := s.repo.CreateItem(item); err != nil {
		return nil, err
	}

	return s.toResponse(item), nil
}

func (s *service) GetItemByID(id uuid.UUID) (*CurriculumItemResponse, error) {
	item, err := s.repo.GetItemByID(id)
	if err != nil {
		return nil, ErrCurriculumItemNotFound
	}

	response := s.toResponse(item)

	// Load item details
	itemDetails, err := s.loadItemDetails(item.ItemType, item.ItemID)
	if err == nil {
		response.ItemDetails = itemDetails
	}

	return response, nil
}

func (s *service) GetCurriculum(courseID uuid.UUID) (*FullCurriculumResponse, error) {
	items, err := s.repo.GetItemsByCourse(courseID)
	if err != nil {
		return nil, err
	}

	// Count by type
	sectionCount, _ := s.repo.CountByCourseAndType(courseID, ItemTypeSection)
	lessonCount, _ := s.repo.CountByCourseAndType(courseID, ItemTypeLesson)
	assignmentCount, _ := s.repo.CountByCourseAndType(courseID, ItemTypeAssignment)
	quizCount, _ := s.repo.CountByCourseAndType(courseID, ItemTypeQuiz)

	// Build hierarchical structure
	itemMap := make(map[uuid.UUID]*CurriculumItemDetail)
	var rootItems []CurriculumItemDetail

	// First pass: create all items
	for _, item := range items {
		response := s.toResponse(&item)
		itemDetails, err := s.loadItemDetails(item.ItemType, item.ItemID)
		if err == nil {
			response.ItemDetails = itemDetails
		}

		detail := CurriculumItemDetail{
			CurriculumItem: *response,
			Children:       []CurriculumItemDetail{},
		}
		itemMap[item.ID] = &detail

		if item.ParentID == nil {
			rootItems = append(rootItems, detail)
		}
	}

	// Second pass: build hierarchy
	for _, item := range items {
		if item.ParentID != nil {
			if parent, exists := itemMap[*item.ParentID]; exists {
				if child, exists := itemMap[item.ID]; exists {
					parent.Children = append(parent.Children, *child)
				}
			}
		}
	}

	return &FullCurriculumResponse{
		CourseID:         courseID,
		Items:            rootItems,
		TotalItems:       len(items),
		TotalSections:    int(sectionCount),
		TotalLessons:     int(lessonCount),
		TotalQuizzes:     int(quizCount),
		TotalAssignments: int(assignmentCount),
	}, nil
}

func (s *service) UpdateItem(id uuid.UUID, req *UpdateCurriculumItemRequest) (*CurriculumItemResponse, error) {
	item, err := s.repo.GetItemByID(id)
	if err != nil {
		return nil, ErrCurriculumItemNotFound
	}

	if req.Position != nil {
		item.Position = *req.Position
	}
	if req.IsMandatory != nil {
		item.IsMandatory = *req.IsMandatory
	}

	if err := s.repo.UpdateItem(item); err != nil {
		return nil, err
	}

	return s.toResponse(item), nil
}

func (s *service) DeleteItem(id uuid.UUID) error {
	_, err := s.repo.GetItemByID(id)
	if err != nil {
		return ErrCurriculumItemNotFound
	}
	return s.repo.DeleteItem(id)
}

func (s *service) ReorderItems(req *ReorderCurriculumItemsRequest) error {
	for _, item := range req.Items {
		if err := s.repo.UpdatePosition(item.ID, item.Position); err != nil {
			return err
		}
	}
	return nil
}

// Helper methods

func (s *service) toResponse(item *CurriculumItem) *CurriculumItemResponse {
	return &CurriculumItemResponse{
		ID:          item.ID,
		CourseID:    item.CourseID,
		ItemType:    item.ItemType,
		ItemID:      item.ItemID,
		ParentID:    item.ParentID,
		Position:    item.Position,
		IsMandatory: item.IsMandatory,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}

func (s *service) loadItemDetails(itemType CurriculumItemType, itemID uuid.UUID) (interface{}, error) {
	switch itemType {
	case ItemTypeSection:
		return s.sectionService.GetSectionByID(itemID)
	case ItemTypeLesson:
		return s.lessonService.GetLessonByID(itemID)
	case ItemTypeAssignment:
		return s.assignmentService.GetByID(itemID)
	case ItemTypeQuiz:
		return s.quizService.GetQuizByID(itemID)
	default:
		return nil, errors.New("unknown item type")
	}
}
