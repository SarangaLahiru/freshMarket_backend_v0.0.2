package services

import (
	"ecommerce-api/internal/domain/entities"
	"ecommerce-api/internal/domain/repositories"
	"strconv"

	"github.com/google/uuid"
)

type ProductService struct {
	productRepo repositories.ProductRepository
	categoryRepo repositories.CategoryRepository
	reviewRepo  repositories.ReviewRepository
}

func NewProductService(productRepo repositories.ProductRepository, categoryRepo repositories.CategoryRepository, reviewRepo repositories.ReviewRepository) *ProductService {
	return &ProductService{
		productRepo:  productRepo,
		categoryRepo: categoryRepo,
		reviewRepo:   reviewRepo,
	}
}

func (s *ProductService) GetAllProducts(orgID uuid.UUID, params map[string]string) ([]entities.Product, error) {
	filters := make(map[string]interface{})
	
	if category := params["category"]; category != "" {
		if categoryID, err := uuid.Parse(category); err == nil {
			filters["category"] = categoryID
		}
	}
	
	if search := params["search"]; search != "" {
		filters["search"] = search
	}
	
	if featured := params["featured"]; featured == "true" {
		filters["featured"] = true
	}
	
	if onSale := params["onSale"]; onSale == "true" {
		filters["onSale"] = true
	}
	
	if limit := params["limit"]; limit != "" {
		if l, err := strconv.Atoi(limit); err == nil {
			filters["limit"] = l
		}
	}
	
	if offset := params["offset"]; offset != "" {
		if o, err := strconv.Atoi(offset); err == nil {
			filters["offset"] = o
		}
	}
	
	return s.productRepo.GetAll(orgID, filters)
}

func (s *ProductService) GetProductByID(id uuid.UUID, orgID uuid.UUID) (*entities.Product, error) {
	return s.productRepo.GetByID(id, orgID)
}

func (s *ProductService) GetFeaturedProducts(orgID uuid.UUID) ([]entities.Product, error) {
	return s.productRepo.GetFeatured(orgID)
}

func (s *ProductService) GetFlashSaleProducts(orgID uuid.UUID) ([]entities.Product, error) {
	return s.productRepo.GetOnSale(orgID)
}

func (s *ProductService) GetProductsByCategory(categoryID uuid.UUID, orgID uuid.UUID) ([]entities.Product, error) {
	return s.productRepo.GetByCategory(categoryID, orgID)
}

func (s *ProductService) GetProductReviews(productID uuid.UUID, orgID uuid.UUID) ([]entities.ProductReview, error) {
	return s.reviewRepo.GetByProductID(productID, orgID)
}

func (s *ProductService) AddProductReview(review *entities.ProductReview) error {
	return s.reviewRepo.Create(review)
}