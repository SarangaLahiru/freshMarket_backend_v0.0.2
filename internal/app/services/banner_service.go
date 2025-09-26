package services

import (
	"ecommerce-api/internal/domain/entities"
	"ecommerce-api/internal/domain/repositories"

	"github.com/google/uuid"
)

type BannerService struct {
	bannerRepo repositories.BannerRepository
}

func NewBannerService(bannerRepo repositories.BannerRepository) *BannerService {
	return &BannerService{
		bannerRepo: bannerRepo,
	}
}

func (s *BannerService) GetAllBanners(orgID uuid.UUID) ([]entities.Banner, error) {
	return s.bannerRepo.GetAll(orgID)
}

func (s *BannerService) GetBannerByID(id uuid.UUID, orgID uuid.UUID) (*entities.Banner, error) {
	return s.bannerRepo.GetByID(id, orgID)
}