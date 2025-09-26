package repositories

import (
	"ecommerce-api/internal/domain/entities"
	"ecommerce-api/internal/domain/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type productRepositoryImpl struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) repositories.ProductRepository {
	return &productRepositoryImpl{db: db}
}

func (r *productRepositoryImpl) GetAll(orgID uuid.UUID, filters map[string]interface{}) ([]entities.Product, error) {
	var products []entities.Product
	query := r.db.Preload("Category").Preload("Images").Where("organization_id = ?", orgID)

	if category, ok := filters["category"]; ok {
		query = query.Where("category_id = ?", category)
	}
	if search, ok := filters["search"]; ok {
		query = query.Where("name LIKE ?", "%"+search.(string)+"%")
	}
	if featured, ok := filters["featured"]; ok && featured.(bool) {
		query = query.Where("is_featured = ?", true)
	}
	if onSale, ok := filters["onSale"]; ok && onSale.(bool) {
		query = query.Where("is_on_sale = ?", true)
	}
	if limit, ok := filters["limit"]; ok {
		query = query.Limit(limit.(int))
	}
	if offset, ok := filters["offset"]; ok {
		query = query.Offset(offset.(int))
	}

	err := query.Find(&products).Error
	return products, err
}

func (r *productRepositoryImpl) GetByID(id uuid.UUID, orgID uuid.UUID) (*entities.Product, error) {
	var product entities.Product
	err := r.db.Preload("Category").Preload("Images").Preload("Tags").
		Where("id = ? AND organization_id = ?", id, orgID).First(&product).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepositoryImpl) GetFeatured(orgID uuid.UUID) ([]entities.Product, error) {
	var products []entities.Product
	err := r.db.Preload("Category").Preload("Images").
		Where("organization_id = ? AND is_featured = ?", orgID, true).Find(&products).Error
	return products, err
}

func (r *productRepositoryImpl) GetOnSale(orgID uuid.UUID) ([]entities.Product, error) {
	var products []entities.Product
	err := r.db.Preload("Category").Preload("Images").
		Where("organization_id = ? AND is_on_sale = ?", orgID, true).Find(&products).Error
	return products, err
}

func (r *productRepositoryImpl) GetByCategory(categoryID uuid.UUID, orgID uuid.UUID) ([]entities.Product, error) {
	var products []entities.Product
	err := r.db.Preload("Category").Preload("Images").
		Where("category_id = ? AND organization_id = ?", categoryID, orgID).Find(&products).Error
	return products, err
}

func (r *productRepositoryImpl) Create(product *entities.Product) error {
	return r.db.Create(product).Error
}

func (r *productRepositoryImpl) Update(product *entities.Product) error {
	return r.db.Save(product).Error
}

func (r *productRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&entities.Product{}, id).Error
}