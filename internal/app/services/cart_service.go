package services

import (
	"errors"
	"ecommerce-api/internal/domain/entities"
	"ecommerce-api/internal/domain/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CartService struct {
	cartRepo    repositories.CartRepository
	productRepo repositories.ProductRepository
}

type AddToCartRequest struct {
	ProductID string `json:"productId" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
}

type UpdateCartRequest struct {
	ItemID   string `json:"itemId" binding:"required"`
	Quantity int    `json:"quantity" binding:"required,min=1"`
}

func NewCartService(cartRepo repositories.CartRepository, productRepo repositories.ProductRepository) *CartService {
	return &CartService{
		cartRepo:    cartRepo,
		productRepo: productRepo,
	}
}

func (s *CartService) GetUserCart(userID uuid.UUID, orgID uuid.UUID) ([]entities.CartItem, error) {
	return s.cartRepo.GetByUserID(userID, orgID)
}

func (s *CartService) AddToCart(userID uuid.UUID, orgID uuid.UUID, req *AddToCartRequest) error {
	productID, err := uuid.Parse(req.ProductID)
	if err != nil {
		return errors.New("invalid product ID")
	}

	// Verify product exists and belongs to the organization
	product, err := s.productRepo.GetByID(productID, orgID)
	if err != nil {
		return errors.New("product not found")
	}

	if !product.InStock || product.StockCount < req.Quantity {
		return errors.New("insufficient stock")
	}

	// Check if item already exists in cart
	existingItem, err := s.cartRepo.GetByUserAndProduct(userID, productID)
	if err == nil {
		// Update quantity
		existingItem.Quantity += req.Quantity
		return s.cartRepo.Update(existingItem)
	}

	// Create new cart item
	cartItem := &entities.CartItem{
		UserID:         userID,
		ProductID:      productID,
		OrganizationID: orgID,
		Quantity:       req.Quantity,
	}

	return s.cartRepo.Create(cartItem)
}

func (s *CartService) UpdateCartItem(userID uuid.UUID, orgID uuid.UUID, req *UpdateCartRequest) error {
	itemID, err := uuid.Parse(req.ItemID)
	if err != nil {
		return errors.New("invalid item ID")
	}

	cartItem, err := s.cartRepo.GetByID(itemID)
	if err != nil {
		return errors.New("cart item not found")
	}

	// Verify ownership
	if cartItem.UserID != userID || cartItem.OrganizationID != orgID {
		return errors.New("unauthorized")
	}

	// Verify stock
	product, err := s.productRepo.GetByID(cartItem.ProductID, orgID)
	if err != nil {
		return errors.New("product not found")
	}

	if !product.InStock || product.StockCount < req.Quantity {
		return errors.New("insufficient stock")
	}

	cartItem.Quantity = req.Quantity
	return s.cartRepo.Update(cartItem)
}

func (s *CartService) RemoveFromCart(userID uuid.UUID, orgID uuid.UUID, itemIDStr string) error {
	itemID, err := uuid.Parse(itemIDStr)
	if err != nil {
		return errors.New("invalid item ID")
	}

	cartItem, err := s.cartRepo.GetByID(itemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("cart item not found")
		}
		return err
	}

	// Verify ownership
	if cartItem.UserID != userID || cartItem.OrganizationID != orgID {
		return errors.New("unauthorized")
	}

	return s.cartRepo.Delete(itemID)
}