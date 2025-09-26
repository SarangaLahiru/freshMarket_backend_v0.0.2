package handlers

import (
	"net/http"

	"ecommerce-api/internal/app/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BannerHandler struct {
	bannerService *services.BannerService
}

func NewBannerHandler(bannerService *services.BannerService) *BannerHandler {
	return &BannerHandler{
		bannerService: bannerService,
	}
}

func (h *BannerHandler) GetAllBanners(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	orgID := tenantID.(uuid.UUID)

	banners, err := h.bannerService.GetAllBanners(orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get banners",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Banners retrieved successfully",
		"data":    banners,
	})
}