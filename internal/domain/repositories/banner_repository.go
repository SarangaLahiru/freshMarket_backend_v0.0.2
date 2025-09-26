package repositories

import (
	"ecommerce-api/internal/domain/entities"

	"github.com/google/uuid"
)

type BannerRepository interface {
	GetAll(orgID uuid.UUID) ([]entities.Banner, error)
	GetByID(id uuid.UUID, orgID uuid.UUID) (*entities.Banner, error)
	Create(banner *entities.Banner) error
	Update(banner *entities.Banner) error
	Delete(id uuid.UUID) error
}