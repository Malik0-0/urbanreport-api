package repositories

import (
	"github.com/google/uuid"
	"gorm.io/gorm"

	"urbanreport-api/models"
)

type IssueRepository struct {
	DB *gorm.DB
}

func NewIssueRepository(db *gorm.DB) *IssueRepository {
	return &IssueRepository{DB: db}
}

func (r *IssueRepository) Create(issue *models.Issue) error {
	return r.DB.Create(issue).Error
}

func (r *IssueRepository) GetByUser(userID uuid.UUID) ([]models.Issue, error) {
	var list []models.Issue
	if err := r.DB.Where("created_by = ?", userID).Preload("Category").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *IssueRepository) GetAll() ([]models.Issue, error) {
	var list []models.Issue
	if err := r.DB.Preload("Category").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *IssueRepository) GetByID(id uuid.UUID) (*models.Issue, error) {
	var i models.Issue
	if err := r.DB.Preload("Category").First(&i, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &i, nil
}

func (r *IssueRepository) Update(issue *models.Issue) error {
	return r.DB.Save(issue).Error
}
