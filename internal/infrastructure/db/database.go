package db

import (
	"ecommerce-api/internal/domain/entities"
	"fmt"
	"log"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitDB() (*gorm.DB, error) {
	// Read the environment variables
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	if dbHost == "" || dbPort == "" || dbUser == "" || dbName == "" {
		log.Fatal("DB connection details are missing in the environment variables")
	}

	// Build the DSN (Data Source Name) string
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	// Open the connection
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	return db, nil
}

func Migrate(db *gorm.DB) error {
	// Auto-migrate all tables
	err := db.AutoMigrate(
		&entities.Organization{},
		&entities.Role{},
		&entities.User{},
		&entities.UserRole{},
		&entities.Address{},
		&entities.Category{},
		&entities.Product{},
		&entities.ProductTag{},
		&entities.ProductImage{},
		&entities.Offer{},
		&entities.OfferCategory{},
		&entities.OfferProduct{},
		&entities.CartItem{},
		&entities.ProductReview{},
		&entities.OTP{},
		&entities.Banner{},
	)
	if err != nil {
		return err
	}

	// Seed initial data
	if err := seedData(db); err != nil {
		return err
	}

	return nil
}

func seedData(db *gorm.DB) error {
	// Check if roles exist
	var roleCount int64
	db.Model(&entities.Role{}).Count(&roleCount)
	if roleCount == 0 {
		roles := []entities.Role{
			{Name: "customer", Description: stringPtr("Customer role")},
			{Name: "admin", Description: stringPtr("Admin role")},
			{Name: "super_admin", Description: stringPtr("Super admin role")},
		}
		for _, role := range roles {
			if err := db.Create(&role).Error; err != nil {
				return err
			}
		}
	}

	// Check if organizations exist
	var orgCount int64
	db.Model(&entities.Organization{}).Count(&orgCount)
	if orgCount == 0 {
		orgs := []entities.Organization{
			{Name: "FreshMart", Slug: "freshmart", Description: stringPtr("Fresh groceries and produce")},
			{Name: "MeatLovers", Slug: "meatlovers", Description: stringPtr("Premium meat products")},
			{Name: "SweetTreats", Slug: "sweettreats", Description: stringPtr("Delicious sweets and desserts")},
		}
		for _, org := range orgs {
			if err := db.Create(&org).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

func stringPtr(s string) *string {
	return &s
}
