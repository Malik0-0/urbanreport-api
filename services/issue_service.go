package services

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"urbanreport-api/models"
	"urbanreport-api/repositories"
)

type IssueService struct {
	Issues *repositories.IssueRepository
}

func NewIssueService(ir *repositories.IssueRepository) *IssueService {
	return &IssueService{Issues: ir}
}

func (s *IssueService) Create(issue *models.Issue) error {
	if issue.Title == "" || issue.Description == "" {
		return errors.New("title and description required")
	}
	issue.ID = uuid.New()
	issue.Status = models.StatusSubmitted
	issue.CreatedAt = time.Now()
	return s.Issues.Create(issue)
}

func (s *IssueService) GetByUser(userID uuid.UUID) ([]models.Issue, error) {
	return s.Issues.GetByUser(userID)
}

func (s *IssueService) GetAll() ([]models.Issue, error) {
	return s.Issues.GetAll()
}

func (s *IssueService) UpdateStatus(id uuid.UUID, status models.IssueStatus) (*models.Issue, error) {
	i, err := s.Issues.GetByID(id)
	if err != nil {
		return nil, err
	}
	i.Status = status
	if err := s.Issues.Update(i); err != nil {
		return nil, err
	}
	return i, nil
}
