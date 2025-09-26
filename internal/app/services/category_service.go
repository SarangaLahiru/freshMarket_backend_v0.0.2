package services

import (
	"ecommerce-api/internal/domain/entities"
	"ecommerce-api/internal/domain/repositories"

	"github.com/google/uuid"
)

type CategoryService struct {
	categoryRepo repositories.CategoryRepository
	productRepo  repositories.ProductRepository
}

func NewCategoryService(categoryRepo repositories.CategoryRepository, productRepo repositories.ProductRepository) *CategoryService {
	return &CategoryService{
		categoryRepo: categoryRepo,
		productRepo:  productRepo,
	}
}

func (s *CategoryService) GetAllCategories(orgID uuid.UUID) ([]entities.Category, error) {
	return s.categoryRepo.GetAll(orgID)
}

func (s *CategoryService) GetCategoryByID(id uuid.UUID, orgID uuid.UUID) (*entities.Category, error) {
	return s.categoryRepo.GetByID(id, orgID)
}

func (s *CategoryService) GetCategoryProducts(categoryID uuid.UUID, orgID uuid.UUID) ([]entities.Product, error) {
	return s.productRepo.GetByCategory(categoryID, orgID)
}