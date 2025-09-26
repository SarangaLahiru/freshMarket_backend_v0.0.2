package repositories

import (
	"ecommerce-api/internal/domain/entities"
	"ecommerce-api/internal/domain/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type organizationRepositoryImpl struct {
	db *gorm.DB
}

func NewOrganizationRepository(db *gorm.DB) repositories.OrganizationRepository {
	return &organizationRepositoryImpl{db: db}
}

func (r *organizationRepositoryImpl) GetByID(id uuid.UUID) (*entities.Organization, error) {
	var org entities.Organization
	err := r.db.Where("id = ?", id).First(&org).Error
	if err != nil {
		return nil, err
	}
	return &org, nil
}

func (r *organizationRepositoryImpl) GetBySlug(slug string) (*entities.Organization, error) {
	var org entities.Organization
	err := r.db.Where("slug = ?", slug).First(&org).Error
	if err != nil {
		return nil, err
	}
	return &org, nil
}

func (r *organizationRepositoryImpl) GetByIDOrSlug(identifier string) (*entities.Organization, error) {
	var org entities.Organization
	
	// Try to parse as UUID first
	if id, err := uuid.Parse(identifier); err == nil {
		if err := r.db.Where("id = ?", id).First(&org).Error; err == nil {
			return &org, nil
		}
	}
	
	// Fall back to slug
	err := r.db.Where("slug = ?", identifier).First(&org).Error
	if err != nil {
		return nil, err
	}
	return &org, nil
}

func (r *organizationRepositoryImpl) Create(org *entities.Organization) error {
	return r.db.Create(org).Error
}

func (r *organizationRepositoryImpl) Update(org *entities.Organization) error {
	return r.db.Save(org).Error
}

func (r *organizationRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&entities.Organization{}, id).Error
}

func (r *organizationRepositoryImpl) GetAll() ([]entities.Organization, error) {
	var orgs []entities.Organization
	err := r.db.Find(&orgs).Error
	return orgs, err
}