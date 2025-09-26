package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProductReview struct {
	ID             uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	ProductID      uuid.UUID      `json:"product_id" gorm:"type:char(36);not null;index"`
	UserID         uuid.UUID      `json:"user_id" gorm:"type:char(36);not null;index"`
	OrganizationID uuid.UUID      `json:"organization_id" gorm:"type:char(36);not null;index"`
	Rating         int            `json:"rating" gorm:"not null"`
	Comment        *string        `json:"comment"`
	IsVerified     bool           `json:"is_verified" gorm:"default:false"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Product      *Product      `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	User         *User         `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Organization *Organization `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
}

func (pr *ProductReview) BeforeCreate(tx *gorm.DB) error {
	if pr.ID == uuid.Nil {
		pr.ID = uuid.New()
	}
	return nil
}