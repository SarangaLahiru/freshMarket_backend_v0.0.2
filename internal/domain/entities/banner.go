package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Banner struct {
	ID             uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	OrganizationID uuid.UUID      `json:"organization_id" gorm:"type:char(36);not null;index"`
	Title          string         `json:"title" gorm:"not null"`
	Subtitle       *string        `json:"subtitle"`
	Description    *string        `json:"description"`
	Image          string         `json:"image" gorm:"not null"`
	ImageAlt       *string        `json:"image_alt"`
	Icon           *string        `json:"icon"`
	IsActive       bool           `json:"is_active" gorm:"default:true"`
	SortOrder      int            `json:"sort_order" gorm:"default:0"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Organization *Organization `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
}

func (b *Banner) BeforeCreate(tx *gorm.DB) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	return nil
}