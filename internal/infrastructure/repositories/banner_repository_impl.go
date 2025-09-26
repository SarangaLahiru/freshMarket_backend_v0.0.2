package repositories

import (
	"ecommerce-api/internal/domain/entities"
	"ecommerce-api/internal/domain/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type bannerRepositoryImpl struct {
	db *gorm.DB
}

func NewBannerRepository(db *gorm.DB) repositories.BannerRepository {
	return &bannerRepositoryImpl{db: db}
}

func (r *bannerRepositoryImpl) GetAll(orgID uuid.UUID) ([]entities.Banner, error) {
	var banners []entities.Banner
	err := r.db.Where("organization_id = ? AND is_active = ?", orgID, true).
		Order("sort_order ASC").Find(&banners).Error
	return banners, err
}

func (r *bannerRepositoryImpl) GetByID(id uuid.UUID, orgID uuid.UUID) (*entities.Banner, error) {
	var banner entities.Banner
	err := r.db.Where("id = ? AND organization_id = ?", id, orgID).First(&banner).Error
	if err != nil {
		return nil, err
	}
	return &banner, nil
}

func (r *bannerRepositoryImpl) Create(banner *entities.Banner) error {
	return r.db.Create(banner).Error
}

func (r *bannerRepositoryImpl) Update(banner *entities.Banner) error {
	return r.db.Save(banner).Error
}

func (r *bannerRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&entities.Banner{}, id).Error
}