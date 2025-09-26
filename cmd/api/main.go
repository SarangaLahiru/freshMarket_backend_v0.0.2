package main

import (
	"log"
	"os"

	"ecommerce-api/internal/app/services"
	"ecommerce-api/internal/infrastructure/db"
	"ecommerce-api/internal/infrastructure/repositories"
	"ecommerce-api/internal/interfaces/http/handlers"
	"ecommerce-api/internal/interfaces/http/middleware"
	"ecommerce-api/internal/interfaces/http/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize database
	database, err := db.InitDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto-migrate the schema
	if err := db.Migrate(database); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Initialize repositories
	orgRepo := repositories.NewOrganizationRepository(database)
	userRepo := repositories.NewUserRepository(database)
	productRepo := repositories.NewProductRepository(database)
	categoryRepo := repositories.NewCategoryRepository(database)
	cartRepo := repositories.NewCartRepository(database)
	offerRepo := repositories.NewOfferRepository(database)
	bannerRepo := repositories.NewBannerRepository(database)
	reviewRepo := repositories.NewReviewRepository(database)
	otpRepo := repositories.NewOTPRepository(database)
	roleRepo := repositories.NewRoleRepository(database)

	// Initialize services
	authService := services.NewAuthService(userRepo, otpRepo, roleRepo, orgRepo)
	productService := services.NewProductService(productRepo, categoryRepo, reviewRepo)
	categoryService := services.NewCategoryService(categoryRepo, productRepo)
	cartService := services.NewCartService(cartRepo, productRepo)
	offerService := services.NewOfferService(offerRepo)
	bannerService := services.NewBannerService(bannerRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	productHandler := handlers.NewProductHandler(productService)
	categoryHandler := handlers.NewCategoryHandler(categoryService)
	cartHandler := handlers.NewCartHandler(cartService)
	offerHandler := handlers.NewOfferHandler(offerService)
	bannerHandler := handlers.NewBannerHandler(bannerService)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware()
	tenantMiddleware := middleware.NewTenantMiddleware(orgRepo)

	// Setup Gin
	r := gin.Default()

	// CORS middleware
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization", "X-Tenant-Id"}
	r.Use(cors.New(config))

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"success": true,
			"message": "API is running",
			"data":    gin.H{"status": "healthy"},
		})
	})

	// Setup routes
	routes.SetupRoutes(r, authHandler, productHandler, categoryHandler, cartHandler, offerHandler, bannerHandler, authMiddleware, tenantMiddleware)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}