package gorm

import (
	"context"
	"github.com/mytheresa/go-hiring-challenge/internal/infrastructure/storage/gorm/models"
	"gorm.io/gorm"
)

type Filter struct {
	MaxPrice *float64
}

type IProductRepository interface {
	GetAllProducts(ctx context.Context, offset int, limit int, filter Filter) ([]models.Product, int64, error)
	GetProductByCategory(ctx context.Context, categoryID string, offset int, limit int, filter Filter) ([]models.Product, int64, error)
}

type ProductsRepository struct {
	db *gorm.DB
}

func NewProductsRepository(db *gorm.DB) IProductRepository {
	return &ProductsRepository{
		db: db,
	}
}

func (r *ProductsRepository) GetAllProducts(ctx context.Context, offset int, limit int, filter Filter) ([]models.Product, int64, error) {
	var (
		products []models.Product
		total    int64
	)

	if err := r.db.WithContext(ctx).
		Model(&models.Product{}).
		Count(&total).
		Error; err != nil {
		return nil, 0, err
	}

	db := r.db.WithContext(ctx).Preload("Variants").Preload("Category").Offset(offset).Limit(limit).Order("id ASC")
	if filter.MaxPrice != nil {
		db = db.Where("products.price < ?", *filter.MaxPrice)
	}

	if err := db.Find(&products).Error; err != nil {
		return nil, 0, err
	}
	return products, total, nil
}

func (r *ProductsRepository) GetProductByCategory(ctx context.Context, code string, offset int, limit int, filter Filter) ([]models.Product, int64, error) {
	var (
		products []models.Product
		total    int64
	)

	if err := r.db.WithContext(ctx).
		Model(&models.Product{}).
		Count(&total).
		Error; err != nil {
		return nil, 0, err
	}

	db := r.db.WithContext(ctx).Debug().
		Joins("JOIN product_categories c ON c.id = products.category_id").
		Where("c.code = ?", code).
		Preload("Category").
		Preload("Variants").
		Offset(offset).
		Limit(limit).
		Order("id ASC")
	if filter.MaxPrice != nil {
		db = db.Where("products.price < ?", *filter.MaxPrice)
	}

	if err := db.Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}
