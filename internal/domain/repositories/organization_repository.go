package repositories

import (
	"ecommerce-api/internal/domain/entities"

	"github.com/google/uuid"
)

type OrganizationRepository interface {
	GetByID(id uuid.UUID) (*entities.Organization, error)
	GetBySlug(slug string) (*entities.Organization, error)
	GetByIDOrSlug(identifier string) (*entities.Organization, error)
	Create(org *entities.Organization) error
	Update(org *entities.Organization) error
	Delete(id uuid.UUID) error
	GetAll() ([]entities.Organization, error)
}