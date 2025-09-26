package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Category struct {
	ID             uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	OrganizationID uuid.UUID      `json:"organization_id" gorm:"type:char(36);not null;index"`
	Name           string         `json:"name" gorm:"not null"`
	Slug           string         `json:"slug" gorm:"not null"`
	Image          *string        `json:"image"`
	ProductCount   int            `json:"product_count" gorm:"default:0"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Organization *Organization `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
	Products     []Product     `json:"products,omitempty"`
}

func (c *Category) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}