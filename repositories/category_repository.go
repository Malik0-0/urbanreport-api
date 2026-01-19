package repositories

import (
	"github.com/google/uuid"
	"gorm.io/gorm"

	"urbanreport-api/models"
)

type CategoryRepository struct {
	DB *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{DB: db}
}

func (r *CategoryRepository) List() ([]models.Category, error) {
	var list []models.Category
	if err := r.DB.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *CategoryRepository) GetByID(id uuid.UUID) (*models.Category, error) {
	var c models.Category
	if err := r.DB.First(&c, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}
