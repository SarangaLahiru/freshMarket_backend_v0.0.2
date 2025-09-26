package repositories

import (
	"ecommerce-api/internal/domain/entities"
	"ecommerce-api/internal/domain/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type userRepositoryImpl struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) repositories.UserRepository {
	return &userRepositoryImpl{db: db}
}

func (r *userRepositoryImpl) GetByID(id uuid.UUID) (*entities.User, error) {
	var user entities.User
	err := r.db.Preload("Organization").Preload("Addresses").Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepositoryImpl) GetByEmail(email string) (*entities.User, error) {
	var user entities.User
	err := r.db.Preload("Organization").Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepositoryImpl) Create(user *entities.User) error {
	return r.db.Create(user).Error
}

func (r *userRepositoryImpl) Update(user *entities.User) error {
	return r.db.Save(user).Error
}

func (r *userRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&entities.User{}, id).Error
}

func (r *userRepositoryImpl) GetUserWithRoles(userID uuid.UUID) (*entities.User, []entities.UserRole, error) {
	var user entities.User
	err := r.db.Preload("Organization").Where("id = ?", userID).First(&user).Error
	if err != nil {
		return nil, nil, err
	}

	var userRoles []entities.UserRole
	err = r.db.Preload("Role").Preload("Organization").Where("user_id = ?", userID).Find(&userRoles).Error
	if err != nil {
		return &user, nil, err
	}

	return &user, userRoles, nil
}

func (r *userRepositoryImpl) CreateUserRole(userRole *entities.UserRole) error {
	return r.db.Create(userRole).Error
}