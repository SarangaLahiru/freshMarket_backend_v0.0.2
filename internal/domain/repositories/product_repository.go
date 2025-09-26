package repositories

import (
	"ecommerce-api/internal/domain/entities"

	"github.com/google/uuid"
)

type ProductRepository interface {
	GetAll(orgID uuid.UUID, filters map[string]interface{}) ([]entities.Product, error)
	GetByID(id uuid.UUID, orgID uuid.UUID) (*entities.Product, error)
	GetFeatured(orgID uuid.UUID) ([]entities.Product, error)
	GetOnSale(orgID uuid.UUID) ([]entities.Product, error)
	GetByCategory(categoryID uuid.UUID, orgID uuid.UUID) ([]entities.Product, error)
	Create(product *entities.Product) error
	Update(product *entities.Product) error
	Delete(id uuid.UUID) error
}