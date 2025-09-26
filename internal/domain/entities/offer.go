package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Offer struct {
	ID             uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	OrganizationID uuid.UUID      `json:"organization_id" gorm:"type:char(36);not null;index"`
	Type           string         `json:"type" gorm:"not null"`
	Title          string         `json:"title" gorm:"not null"`
	Description    *string        `json:"description"`
	Value          Decimal        `json:"value" gorm:"type:decimal(10,2);not null"`
	ValidUntil     time.Time      `json:"valid_until" gorm:"not null"`
	UsageLimit     *int           `json:"usage_limit"`
	UsedCount      int            `json:"used_count" gorm:"default:0"`
	IsActive       bool           `json:"is_active" gorm:"default:true"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Organization     *Organization     `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
	OfferCategories  []OfferCategory   `json:"offer_categories,omitempty"`
	OfferProducts    []OfferProduct    `json:"offer_products,omitempty"`
}

func (o *Offer) BeforeCreate(tx *gorm.DB) error {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	return nil
}

type OfferCategory struct {
	ID         uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	OfferID    uuid.UUID      `json:"offer_id" gorm:"type:char(36);not null;index"`
	CategoryID uuid.UUID      `json:"category_id" gorm:"type:char(36);not null;index"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Offer    *Offer    `json:"offer,omitempty" gorm:"foreignKey:OfferID"`
	Category *Category `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
}

func (oc *OfferCategory) BeforeCreate(tx *gorm.DB) error {
	if oc.ID == uuid.Nil {
		oc.ID = uuid.New()
	}
	return nil
}

type OfferProduct struct {
	ID        uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	OfferID   uuid.UUID      `json:"offer_id" gorm:"type:char(36);not null;index"`
	ProductID uuid.UUID      `json:"product_id" gorm:"type:char(36);not null;index"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Offer   *Offer   `json:"offer,omitempty" gorm:"foreignKey:OfferID"`
	Product *Product `json:"product,omitempty" gorm:"foreignKey:ProductID"`
}

func (op *OfferProduct) BeforeCreate(tx *gorm.DB) error {
	if op.ID == uuid.Nil {
		op.ID = uuid.New()
	}
	return nil
}