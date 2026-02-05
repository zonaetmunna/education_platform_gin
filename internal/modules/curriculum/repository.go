package curriculum

import (
	"education_platform_gin/internal/pkg/database"

	"github.com/google/uuid"
)

type Repository interface {
	// Curriculum Items
	CreateItem(item *CurriculumItem) error
	GetItemByID(id uuid.UUID) (*CurriculumItem, error)
	GetItemsByCourse(courseID uuid.UUID) ([]CurriculumItem, error)
	GetItemsByParent(parentID uuid.UUID) ([]CurriculumItem, error)
	UpdateItem(item *CurriculumItem) error
	DeleteItem(id uuid.UUID) error
	UpdatePosition(id uuid.UUID, position int) error
	CountByCourseAndType(courseID uuid.UUID, itemType CurriculumItemType) (int64, error)
	CheckItemExists(courseID uuid.UUID, itemType CurriculumItemType, itemID uuid.UUID) (bool, error)
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

func (r *repository) CreateItem(item *CurriculumItem) error {
	return database.DB.Create(item).Error
}

func (r *repository) GetItemByID(id uuid.UUID) (*CurriculumItem, error) {
	var item CurriculumItem
	err := database.DB.First(&item, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *repository) GetItemsByCourse(courseID uuid.UUID) ([]CurriculumItem, error) {
	var items []CurriculumItem
	err := database.DB.Where("course_id = ?", courseID).
		Order("position ASC, created_at ASC").
		Find(&items).Error
	return items, err
}

func (r *repository) GetItemsByParent(parentID uuid.UUID) ([]CurriculumItem, error) {
	var items []CurriculumItem
	err := database.DB.Where("parent_id = ?", parentID).
		Order("position ASC, created_at ASC").
		Find(&items).Error
	return items, err
}

func (r *repository) UpdateItem(item *CurriculumItem) error {
	return database.DB.Save(item).Error
}

func (r *repository) DeleteItem(id uuid.UUID) error {
	return database.DB.Delete(&CurriculumItem{}, "id = ?", id).Error
}

func (r *repository) UpdatePosition(id uuid.UUID, position int) error {
	return database.DB.Model(&CurriculumItem{}).
		Where("id = ?", id).
		Update("position", position).Error
}

func (r *repository) CountByCourseAndType(courseID uuid.UUID, itemType CurriculumItemType) (int64, error) {
	var count int64
	err := database.DB.Model(&CurriculumItem{}).
		Where("course_id = ? AND item_type = ?", courseID, itemType).
		Count(&count).Error
	return count, err
}

func (r *repository) CheckItemExists(courseID uuid.UUID, itemType CurriculumItemType, itemID uuid.UUID) (bool, error) {
	var count int64
	err := database.DB.Model(&CurriculumItem{}).
		Where("course_id = ? AND item_type = ? AND item_id = ?", courseID, itemType, itemID).
		Count(&count).Error
	return count > 0, err
}
