package services

import (
	"urbanreport-api/models"
	"urbanreport-api/repositories"
)

type CategoryService struct {
	Repo *repositories.CategoryRepository
}

func NewCategoryService(r *repositories.CategoryRepository) *CategoryService {
	return &CategoryService{Repo: r}
}

func (s *CategoryService) List() ([]models.Category, error) {
	return s.Repo.List()
}
