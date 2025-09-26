package repositories

import (
	"ecommerce-api/internal/domain/entities"

	"github.com/google/uuid"
)

type ReviewRepository interface {
	GetByProductID(productID uuid.UUID, orgID uuid.UUID) ([]entities.ProductReview, error)
	GetByID(id uuid.UUID) (*entities.ProductReview, error)
	Create(review *entities.ProductReview) error
	Update(review *entities.ProductReview) error
	Delete(id uuid.UUID) error
}