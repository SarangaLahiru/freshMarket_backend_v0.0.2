package repositories

import (
	"ecommerce-api/internal/domain/entities"

	"github.com/google/uuid"
)

type OfferRepository interface {
	GetAll(orgID uuid.UUID) ([]entities.Offer, error)
	GetByID(id uuid.UUID, orgID uuid.UUID) (*entities.Offer, error)
	Create(offer *entities.Offer) error
	Update(offer *entities.Offer) error
	Delete(id uuid.UUID) error
}