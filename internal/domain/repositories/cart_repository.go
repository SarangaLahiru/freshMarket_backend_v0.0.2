package repositories

import (
	"ecommerce-api/internal/domain/entities"

	"github.com/google/uuid"
)

type CartRepository interface {
	GetByUserID(userID uuid.UUID, orgID uuid.UUID) ([]entities.CartItem, error)
	GetByID(id uuid.UUID) (*entities.CartItem, error)
	Create(item *entities.CartItem) error
	Update(item *entities.CartItem) error
	Delete(id uuid.UUID) error
	GetByUserAndProduct(userID, productID uuid.UUID) (*entities.CartItem, error)
}