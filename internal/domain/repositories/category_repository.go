package repositories

import (
	"ecommerce-api/internal/domain/entities"

	"github.com/google/uuid"
)

type CategoryRepository interface {
	GetAll(orgID uuid.UUID) ([]entities.Category, error)
	GetByID(id uuid.UUID, orgID uuid.UUID) (*entities.Category, error)
	Create(category *entities.Category) error
	Update(category *entities.Category) error
	Delete(id uuid.UUID) error
}