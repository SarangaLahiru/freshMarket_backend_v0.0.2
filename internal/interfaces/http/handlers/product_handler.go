package handlers

import (
	"net/http"

	"ecommerce-api/internal/app/services"
	"ecommerce-api/internal/domain/entities"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ProductHandler struct {
	productService *services.ProductService
}

func NewProductHandler(productService *services.ProductService) *ProductHandler {
	return &ProductHandler{
		productService: productService,
	}
}

func (h *ProductHandler) GetAllProducts(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	orgID := tenantID.(uuid.UUID)

	// Extract query parameters
	params := make(map[string]string)
	for key, values := range c.Request.URL.Query() {
		if len(values) > 0 {
			params[key] = values[0]
		}
	}

	products, err := h.productService.GetAllProducts(orgID, params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get products",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Products retrieved successfully",
		"data":    products,
	})
}

func (h *ProductHandler) GetProduct(c *gin.Context) {
	productIDStr := c.Param("id")
	productID, err := uuid.Parse(productIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid product ID",
			"error":   "invalid UUID format",
		})
		return
	}

	tenantID, _ := c.Get("tenant_id")
	orgID := tenantID.(uuid.UUID)

	product, err := h.productService.GetProductByID(productID, orgID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Product not found",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Product retrieved successfully",
		"data":    product,
	})
}

func (h *ProductHandler) GetFeaturedProducts(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	orgID := tenantID.(uuid.UUID)

	products, err := h.productService.GetFeaturedProducts(orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get featured products",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Featured products retrieved successfully",
		"data":    products,
	})
}

func (h *ProductHandler) GetFlashSaleProducts(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	orgID := tenantID.(uuid.UUID)

	products, err := h.productService.GetFlashSaleProducts(orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get flash sale products",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Flash sale products retrieved successfully",
		"data":    products,
	})
}

func (h *ProductHandler) GetProductReviews(c *gin.Context) {
	productIDStr := c.Param("id")
	productID, err := uuid.Parse(productIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid product ID",
			"error":   "invalid UUID format",
		})
		return
	}

	tenantID, _ := c.Get("tenant_id")
	orgID := tenantID.(uuid.UUID)

	reviews, err := h.productService.GetProductReviews(productID, orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get product reviews",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Product reviews retrieved successfully",
		"data":    reviews,
	})
}

func (h *ProductHandler) AddProductReview(c *gin.Context) {
	productIDStr := c.Param("id")
	productID, err := uuid.Parse(productIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid product ID",
			"error":   "invalid UUID format",
		})
		return
	}

	userID, _ := c.Get("user_id")
	tenantID, _ := c.Get("tenant_id")

	var req struct {
		Rating  int     `json:"rating" binding:"required,min=1,max=5"`
		Comment *string `json:"comment"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request data",
			"error":   err.Error(),
		})
		return
	}

	review := &entities.ProductReview{
		ProductID:      productID,
		UserID:         userID.(uuid.UUID),
		OrganizationID: tenantID.(uuid.UUID),
		Rating:         req.Rating,
		Comment:        req.Comment,
		IsVerified:     false,
	}

	if err := h.productService.AddProductReview(review); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to add review",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Review added successfully",
		"data":    review,
	})
}
