package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID             uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	OrganizationID *uuid.UUID     `json:"organization_id" gorm:"type:char(36);index"`
	Name           string         `json:"name" gorm:"not null"`
	Email          string         `json:"email" gorm:"uniqueIndex;not null"`
	Phone          *string        `json:"phone"`
	PasswordHash   string         `json:"-" gorm:"not null"`
	Avatar         *string        `json:"avatar"`
	IsVerified     bool           `json:"is_verified" gorm:"default:false"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Organization *Organization `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
	UserRoles    []UserRole    `json:"user_roles,omitempty"`
	Addresses    []Address     `json:"addresses,omitempty"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

type UserRole struct {
	ID             uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	UserID         uuid.UUID      `json:"user_id" gorm:"type:char(36);not null;index"`
	RoleID         uuid.UUID      `json:"role_id" gorm:"type:char(36);not null;index"`
	OrganizationID *uuid.UUID     `json:"organization_id" gorm:"type:char(36);index"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	User         *User         `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Role         *Role         `json:"role,omitempty" gorm:"foreignKey:RoleID"`
	Organization *Organization `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
}

func (ur *UserRole) BeforeCreate(tx *gorm.DB) error {
	if ur.ID == uuid.Nil {
		ur.ID = uuid.New()
	}
	return nil
}