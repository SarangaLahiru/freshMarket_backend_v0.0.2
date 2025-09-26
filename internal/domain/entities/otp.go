package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OTP struct {
	ID             uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	OrganizationID *uuid.UUID     `json:"organization_id" gorm:"type:char(36);index"`
	Email          *string        `json:"email"`
	OTPCode        string         `json:"otp_code" gorm:"not null"`
	ExpiresAt      time.Time      `json:"expires_at" gorm:"not null"`
	IsUsed         bool           `json:"is_used" gorm:"default:false"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Organization *Organization `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
}

func (o *OTP) BeforeCreate(tx *gorm.DB) error {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	return nil
}