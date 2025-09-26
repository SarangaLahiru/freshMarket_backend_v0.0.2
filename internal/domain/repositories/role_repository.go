package repositories

import (
	"ecommerce-api/internal/domain/entities"

	"github.com/google/uuid"
)

type RoleRepository interface {
	GetByName(name string) (*entities.Role, error)
	GetByID(id uuid.UUID) (*entities.Role, error)
	Create(role *entities.Role) error
	GetAll() ([]entities.Role, error)
}