package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Address struct {
	ID             uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	UserID         uuid.UUID      `json:"user_id" gorm:"type:char(36);not null;index"`
	OrganizationID *uuid.UUID     `json:"organization_id" gorm:"type:char(36);index"`
	Type           string         `json:"type" gorm:"not null"`
	Street         string         `json:"street" gorm:"not null"`
	City           string         `json:"city" gorm:"not null"`
	State          string         `json:"state" gorm:"not null"`
	ZipCode        string         `json:"zip_code" gorm:"not null"`
	IsDefault      bool           `json:"is_default" gorm:"default:false"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	User         *User         `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Organization *Organization `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
}

func (a *Address) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}