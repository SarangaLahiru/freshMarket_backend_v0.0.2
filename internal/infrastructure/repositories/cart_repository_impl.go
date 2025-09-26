package repositories

import (
	"ecommerce-api/internal/domain/entities"
	"ecommerce-api/internal/domain/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type cartRepositoryImpl struct {
	db *gorm.DB
}

func NewCartRepository(db *gorm.DB) repositories.CartRepository {
	return &cartRepositoryImpl{db: db}
}

func (r *cartRepositoryImpl) GetByUserID(userID uuid.UUID, orgID uuid.UUID) ([]entities.CartItem, error) {
	var items []entities.CartItem
	err := r.db.Preload("Product").Preload("Product.Category").Preload("Product.Images").
		Where("user_id = ? AND organization_id = ?", userID, orgID).Find(&items).Error
	return items, err
}

func (r *cartRepositoryImpl) GetByID(id uuid.UUID) (*entities.CartItem, error) {
	var item entities.CartItem
	err := r.db.Preload("Product").Where("id = ?", id).First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *cartRepositoryImpl) Create(item *entities.CartItem) error {
	return r.db.Create(item).Error
}

func (r *cartRepositoryImpl) Update(item *entities.CartItem) error {
	return r.db.Save(item).Error
}

func (r *cartRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&entities.CartItem{}, id).Error
}

func (r *cartRepositoryImpl) GetByUserAndProduct(userID, productID uuid.UUID) (*entities.CartItem, error) {
	var item entities.CartItem
	err := r.db.Where("user_id = ? AND product_id = ?", userID, productID).First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}