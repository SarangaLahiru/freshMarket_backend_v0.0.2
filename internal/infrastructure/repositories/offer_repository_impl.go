package repositories

import (
	"ecommerce-api/internal/domain/entities"
	"ecommerce-api/internal/domain/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type offerRepositoryImpl struct {
	db *gorm.DB
}

func NewOfferRepository(db *gorm.DB) repositories.OfferRepository {
	return &offerRepositoryImpl{db: db}
}

func (r *offerRepositoryImpl) GetAll(orgID uuid.UUID) ([]entities.Offer, error) {
	var offers []entities.Offer
	err := r.db.Preload("OfferCategories").Preload("OfferProducts").
		Where("organization_id = ? AND is_active = ?", orgID, true).Find(&offers).Error
	return offers, err
}

func (r *offerRepositoryImpl) GetByID(id uuid.UUID, orgID uuid.UUID) (*entities.Offer, error) {
	var offer entities.Offer
	err := r.db.Preload("OfferCategories").Preload("OfferProducts").
		Where("id = ? AND organization_id = ?", id, orgID).First(&offer).Error
	if err != nil {
		return nil, err
	}
	return &offer, nil
}

func (r *offerRepositoryImpl) Create(offer *entities.Offer) error {
	return r.db.Create(offer).Error
}

func (r *offerRepositoryImpl) Update(offer *entities.Offer) error {
	return r.db.Save(offer).Error
}

func (r *offerRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&entities.Offer{}, id).Error
}