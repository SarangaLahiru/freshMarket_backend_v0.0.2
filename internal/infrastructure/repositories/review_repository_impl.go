package repositories

import (
	"ecommerce-api/internal/domain/entities"
	"ecommerce-api/internal/domain/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type reviewRepositoryImpl struct {
	db *gorm.DB
}

func NewReviewRepository(db *gorm.DB) repositories.ReviewRepository {
	return &reviewRepositoryImpl{db: db}
}

func (r *reviewRepositoryImpl) GetByProductID(productID uuid.UUID, orgID uuid.UUID) ([]entities.ProductReview, error) {
	var reviews []entities.ProductReview
	err := r.db.Preload("User").Where("product_id = ? AND organization_id = ?", productID, orgID).
		Order("created_at DESC").Find(&reviews).Error
	return reviews, err
}

func (r *reviewRepositoryImpl) GetByID(id uuid.UUID) (*entities.ProductReview, error) {
	var review entities.ProductReview
	err := r.db.Preload("User").Where("id = ?", id).First(&review).Error
	if err != nil {
		return nil, err
	}
	return &review, nil
}

func (r *reviewRepositoryImpl) Create(review *entities.ProductReview) error {
	return r.db.Create(review).Error
}

func (r *reviewRepositoryImpl) Update(review *entities.ProductReview) error {
	return r.db.Save(review).Error
}

func (r *reviewRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&entities.ProductReview{}, id).Error
}