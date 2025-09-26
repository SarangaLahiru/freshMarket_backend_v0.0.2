package entities

import (
	"database/sql/driver"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Decimal float64

func (d Decimal) Value() (driver.Value, error) {
	return float64(d), nil
}

func (d *Decimal) Scan(value interface{}) error {
	if value == nil {
		*d = 0
		return nil
	}
	switch v := value.(type) {
	case float64:
		*d = Decimal(v)
	case float32:
		*d = Decimal(v)
	case int64:
		*d = Decimal(v)
	case string:
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return err
		}
		*d = Decimal(f)
	case []byte:
		f, err := strconv.ParseFloat(string(v), 64)
		if err != nil {
			return err
		}
		*d = Decimal(f)
	default:
		return fmt.Errorf("cannot scan %T into Decimal", value)
	}
	return nil
}

type Product struct {
	ID             uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	OrganizationID uuid.UUID      `json:"organization_id" gorm:"type:char(36);not null;index"`
	Name           string         `json:"name" gorm:"not null"`
	Slug           string         `json:"slug" gorm:"not null"`
	Description    *string        `json:"description"`
	Price          Decimal        `json:"price" gorm:"type:decimal(10,2);not null"`
	OriginalPrice  *Decimal       `json:"original_price" gorm:"type:decimal(10,2)"`
	CategoryID     uuid.UUID      `json:"category_id" gorm:"type:char(36);not null;index"`
	Image          *string        `json:"image"`
	Unit           string         `json:"unit" gorm:"not null"`
	StockCount     int            `json:"stock_count" gorm:"default:0"`
	Rating         Decimal        `json:"rating" gorm:"type:decimal(3,1);default:0.0"`
	ReviewCount    int            `json:"review_count" gorm:"default:0"`
	IsFeatured     bool           `json:"is_featured" gorm:"default:false"`
	IsOnSale       bool           `json:"is_on_sale" gorm:"default:false"`
	InStock        bool           `json:"in_stock" gorm:"default:true"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Organization   *Organization   `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
	Category       *Category       `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	Tags           []ProductTag    `json:"tags,omitempty"`
	Images         []ProductImage  `json:"images,omitempty"`
	Reviews        []ProductReview `json:"reviews,omitempty"`
}

func (p *Product) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

type ProductTag struct {
	ID        uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	ProductID uuid.UUID      `json:"product_id" gorm:"type:char(36);not null;index"`
	Tag       string         `json:"tag" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Product *Product `json:"product,omitempty" gorm:"foreignKey:ProductID"`
}

func (pt *ProductTag) BeforeCreate(tx *gorm.DB) error {
	if pt.ID == uuid.Nil {
		pt.ID = uuid.New()
	}
	return nil
}

type ProductImage struct {
	ID        uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	ProductID uuid.UUID      `json:"product_id" gorm:"type:char(36);not null;index"`
	ImageURL  string         `json:"image_url" gorm:"not null"`
	AltText   *string        `json:"alt_text"`
	IsPrimary bool           `json:"is_primary" gorm:"default:false"`
	SortOrder int            `json:"sort_order" gorm:"default:0"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Product *Product `json:"product,omitempty" gorm:"foreignKey:ProductID"`
}

func (pi *ProductImage) BeforeCreate(tx *gorm.DB) error {
	if pi.ID == uuid.Nil {
		pi.ID = uuid.New()
	}
	return nil
}