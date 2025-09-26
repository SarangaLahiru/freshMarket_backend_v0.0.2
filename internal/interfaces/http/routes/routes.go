package routes

import (
	"ecommerce-api/internal/app/services"
	"ecommerce-api/internal/interfaces/http/handlers"
	"ecommerce-api/internal/interfaces/http/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	r *gin.Engine,
	authHandler *handlers.AuthHandler,
	productHandler *handlers.ProductHandler,
	categoryHandler *handlers.CategoryHandler,
	cartHandler *handlers.CartHandler,
	offerHandler *handlers.OfferHandler,
	bannerHandler *handlers.BannerHandler,
	authMiddleware *middleware.AuthMiddleware,
	tenantMiddleware *middleware.TenantMiddleware,
) {
	// Auth routes (no tenant validation)
	auth := r.Group("/api/auth")
	{
		// These don't require X-Tenant-Id
		auth.POST("/login", authHandler.Login)
		auth.POST("/logout", authHandler.Logout)

		// OTP routes can work with or without tenant
		auth.POST("/otp/send", tenantMiddleware.ValidateTenant(), authHandler.SendOTP)
		auth.POST("/otp/verify", authHandler.VerifyOTP)

		// Register can work with or without tenant
		auth.POST("/register", tenantMiddleware.ValidateTenant(), authHandler.Register)

		// Protected auth routes
		auth.GET("/me", authMiddleware.RequireAuth(&services.AuthService{}), authHandler.Me)
		auth.POST("/refresh", authHandler.RefreshToken)
	}

	// API routes (require tenant validation)
	api := r.Group("/api")
	api.Use(tenantMiddleware.ValidateTenant())
	{
		// Products
		api.GET("/products", productHandler.GetAllProducts)
		api.GET("/products/featured", productHandler.GetFeaturedProducts)
		api.GET("/products/flash-sale", productHandler.GetFlashSaleProducts)
		api.GET("/products/:id", productHandler.GetProduct)
		api.GET("/products/:id/reviews", productHandler.GetProductReviews)
		api.POST("/products/:id/reviews", authMiddleware.RequireCustomer(&services.AuthService{}), productHandler.AddProductReview)

		// Categories
		api.GET("/categories", categoryHandler.GetAllCategories)
		api.GET("/categories/:categoryId", categoryHandler.GetCategoryProducts)

		// Cart (requires authentication)
		cartGroup := api.Group("/cart")
		cartGroup.Use(authMiddleware.RequireCustomer(&services.AuthService{}))
		cartGroup.Use(tenantMiddleware.ValidateTenantWithAuth())
		{
			cartGroup.GET("", cartHandler.GetCart)
			cartGroup.POST("", cartHandler.AddToCart)
			cartGroup.PUT("", cartHandler.UpdateCartItem)
			cartGroup.DELETE("", cartHandler.RemoveFromCart)
		}

		// Offers
		api.GET("/offers", offerHandler.GetAllOffers)

		// Banners
		api.GET("/banners", bannerHandler.GetAllBanners)
	}
}
