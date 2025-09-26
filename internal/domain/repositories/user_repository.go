package repositories

import (
	"ecommerce-api/internal/domain/entities"

	"github.com/google/uuid"
)

type UserRepository interface {
	GetByID(id uuid.UUID) (*entities.User, error)
	GetByEmail(email string) (*entities.User, error)
	Create(user *entities.User) error
	Update(user *entities.User) error
	Delete(id uuid.UUID) error
	GetUserWithRoles(userID uuid.UUID) (*entities.User, []entities.UserRole, error)
	CreateUserRole(userRole *entities.UserRole) error
}