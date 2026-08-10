package catalog

import (
	"github.com/syeali-bp/go-practice/internal/catalog/models"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) GetAllVerticals() ([]models.Vertical, error) {
	var verticals []models.Vertical
	err := s.db.
		Where("is_active = ?", true).
		Order("sort_order ASC, name ASC").
		Find(&verticals).Error
	return verticals, err
}

func (s *Service) GetAllCategories() ([]models.Category, error) {
	var categories []models.Category
	err := s.db.
		Where("is_active = ?", true).
		Order("depth ASC, sort_order ASC, name ASC").
		Find(&categories).Error
	return categories, err
}

func (s *Service) GetAllManufacturers() ([]models.Manufacturer, error) {
	var manufacturers []models.Manufacturer
	err := s.db.
		Where("status = ?", "active").
		Order("name ASC").
		Find(&manufacturers).Error
	return manufacturers, err
}

func (s *Service) GetAllBrands() ([]models.Brand, error) {
	var brands []models.Brand
	err := s.db.
		Where("status = ?", "active").
		Order("name ASC").
		Find(&brands).Error
	return brands, err
}

func (s *Service) GetAllAttributeDefinitions() ([]models.AttributeDefinition, error) {
	var attributes []models.AttributeDefinition
	err := s.db.
		Order("category_id ASC, sort_order ASC, name ASC").
		Find(&attributes).Error
	return attributes, err
}
