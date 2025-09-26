package services

import (
	"ecommerce-api/internal/domain/entities"
	"ecommerce-api/internal/domain/repositories"

	"github.com/google/uuid"
)

type OfferService struct {
	offerRepo repositories.OfferRepository
}

func NewOfferService(offerRepo repositories.OfferRepository) *OfferService {
	return &OfferService{
		offerRepo: offerRepo,
	}
}

func (s *OfferService) GetAllOffers(orgID uuid.UUID) ([]entities.Offer, error) {
	return s.offerRepo.GetAll(orgID)
}

func (s *OfferService) GetOfferByID(id uuid.UUID, orgID uuid.UUID) (*entities.Offer, error) {
	return s.offerRepo.GetByID(id, orgID)
}