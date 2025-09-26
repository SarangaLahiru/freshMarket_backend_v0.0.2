package middleware

import (
	"net/http"

	"ecommerce-api/internal/domain/repositories"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TenantMiddleware struct {
	orgRepo repositories.OrganizationRepository
}

func NewTenantMiddleware(orgRepo repositories.OrganizationRepository) *TenantMiddleware {
	return &TenantMiddleware{
		orgRepo: orgRepo,
	}
}

func (m *TenantMiddleware) ValidateTenant() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := c.GetHeader("X-Tenant-Id")
		if tenantID == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "X-Tenant-Id header is required",
				"error":   "missing tenant identifier",
			})
			c.Abort()
			return
		}

		// Resolve tenant ID to organization
		org, err := m.orgRepo.GetByIDOrSlug(tenantID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Invalid X-Tenant-Id",
				"error":   "organization not found",
			})
			c.Abort()
			return
		}

		if !org.IsActive {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"message": "Organization is inactive",
				"error":   "inactive organization",
			})
			c.Abort()
			return
		}

		// Store organization info in context
		c.Set("tenant_id", org.ID)
		c.Set("organization", org)

		c.Next()
	}
}

func (m *TenantMiddleware) ValidateTenantWithAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// First validate tenant
		m.ValidateTenant()(c)
		if c.IsAborted() {
			return
		}

		// If user is authenticated, validate organization membership
		if userOrgID, exists := c.Get("organization_id"); exists {
			tenantID, _ := c.Get("tenant_id")
			roles, _ := c.Get("roles")

			// Allow super_admin to access any organization
			if rolesSlice, ok := roles.([]string); ok {
				for _, role := range rolesSlice {
					if role == "super_admin" {
						c.Next()
						return
					}
				}
			}

			// For non-super_admin users, validate organization match
			if userOrgID != nil {
				userOrgUUID := userOrgID.(*uuid.UUID)
				tenantUUID := tenantID.(uuid.UUID)
				
				if userOrgUUID == nil || *userOrgUUID != tenantUUID {
					c.JSON(http.StatusForbidden, gin.H{
						"success": false,
						"message": "Access denied: User does not belong to this organization",
						"error":   "organization mismatch",
					})
					c.Abort()
					return
				}
			}
		}

		c.Next()
	}
}