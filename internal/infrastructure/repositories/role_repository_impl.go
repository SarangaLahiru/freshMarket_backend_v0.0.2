package repositories

import (
	"ecommerce-api/internal/domain/entities"
	"ecommerce-api/internal/domain/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type roleRepositoryImpl struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) repositories.RoleRepository {
	return &roleRepositoryImpl{db: db}
}

func (r *roleRepositoryImpl) GetByName(name string) (*entities.Role, error) {
	var role entities.Role
	err := r.db.Where("name = ?", name).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepositoryImpl) GetByID(id uuid.UUID) (*entities.Role, error) {
	var role entities.Role
	err := r.db.Where("id = ?", id).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepositoryImpl) Create(role *entities.Role) error {
	return r.db.Create(role).Error
}

func (r *roleRepositoryImpl) GetAll() ([]entities.Role, error) {
	var roles []entities.Role
	err := r.db.Find(&roles).Error
	return roles, err
}