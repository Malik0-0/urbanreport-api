package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IssueStatus string

const (
	StatusSubmitted IssueStatus = "submitted"
	StatusInReview  IssueStatus = "in_review"
	StatusResolved  IssueStatus = "resolved"
)

type Issue struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	Title       string         `gorm:"size:255;not null" json:"title"`
	Description string         `gorm:"type:text;not null" json:"description"`
	CategoryID  uuid.UUID      `gorm:"type:uuid;not null" json:"category_id"`
	Category    Category       `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Status      IssueStatus    `gorm:"type:varchar(50);default:'submitted'" json:"status"`
	Latitude    float64        `json:"latitude"`
	Longitude   float64        `json:"longitude"`
	PhotoURL    string         `gorm:"size:1024" json:"photo_url"`
	CreatedBy   uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"-"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (i *Issue) BeforeCreate(tx *gorm.DB) (err error) {
	if i.ID == uuid.Nil {
		i.ID = uuid.New()
	}
	return nil
}
