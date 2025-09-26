package repositories

import (
	"ecommerce-api/internal/domain/entities"
	"ecommerce-api/internal/domain/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type categoryRepositoryImpl struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) repositories.CategoryRepository {
	return &categoryRepositoryImpl{db: db}
}

func (r *categoryRepositoryImpl) GetAll(orgID uuid.UUID) ([]entities.Category, error) {
	var categories []entities.Category
	err := r.db.Where("organization_id = ?", orgID).Find(&categories).Error
	return categories, err
}

func (r *categoryRepositoryImpl) GetByID(id uuid.UUID, orgID uuid.UUID) (*entities.Category, error) {
	var category entities.Category
	err := r.db.Where("id = ? AND organization_id = ?", id, orgID).First(&category).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *categoryRepositoryImpl) Create(category *entities.Category) error {
	return r.db.Create(category).Error
}

func (r *categoryRepositoryImpl) Update(category *entities.Category) error {
	return r.db.Save(category).Error
}

func (r *categoryRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&entities.Category{}, id).Error
}