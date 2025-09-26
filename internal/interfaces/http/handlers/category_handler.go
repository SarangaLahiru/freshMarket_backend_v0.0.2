package handlers

import (
	"net/http"

	"ecommerce-api/internal/app/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CategoryHandler struct {
	categoryService *services.CategoryService
}

func NewCategoryHandler(categoryService *services.CategoryService) *CategoryHandler {
	return &CategoryHandler{
		categoryService: categoryService,
	}
}

func (h *CategoryHandler) GetAllCategories(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	orgID := tenantID.(uuid.UUID)

	categories, err := h.categoryService.GetAllCategories(orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get categories",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Categories retrieved successfully",
		"data":    categories,
	})
}

func (h *CategoryHandler) GetCategoryProducts(c *gin.Context) {
	categoryIDStr := c.Param("categoryId")
	categoryID, err := uuid.Parse(categoryIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid category ID",
			"error":   "invalid UUID format",
		})
		return
	}

	tenantID, _ := c.Get("tenant_id")
	orgID := tenantID.(uuid.UUID)

	products, err := h.categoryService.GetCategoryProducts(categoryID, orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get category products",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Category products retrieved successfully",
		"data":    products,
	})
}