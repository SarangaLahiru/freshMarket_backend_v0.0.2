package handlers

import (
	"net/http"

	"ecommerce-api/internal/app/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type OfferHandler struct {
	offerService *services.OfferService
}

func NewOfferHandler(offerService *services.OfferService) *OfferHandler {
	return &OfferHandler{
		offerService: offerService,
	}
}

func (h *OfferHandler) GetAllOffers(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	orgID := tenantID.(uuid.UUID)

	offers, err := h.offerService.GetAllOffers(orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get offers",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Offers retrieved successfully",
		"data":    offers,
	})
}