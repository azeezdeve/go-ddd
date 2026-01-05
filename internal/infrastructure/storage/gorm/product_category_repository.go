package gorm

import (
	"context"
	"errors"
	"github.com/mytheresa/go-hiring-challenge/internal/infrastructure/storage/gorm/models"
	"gorm.io/gorm"
)

type IProductCategoryRepository interface {
	Create(ctx context.Context, data models.ProductCategory) error
	GetAll(ctx context.Context) ([]models.ProductCategory, error)
	GetByCode(ctx context.Context, code string) (*models.ProductCategory, error)
}

type ProductCategoryRepository struct {
	db *gorm.DB
}

func NewProductCategoryRepository(db *gorm.DB) IProductCategoryRepository {
	return &ProductCategoryRepository{
		db: db,
	}
}

func (p ProductCategoryRepository) Create(ctx context.Context, data models.ProductCategory) error {
	return p.db.WithContext(ctx).Create(&data).Error
}

func (p ProductCategoryRepository) GetAll(ctx context.Context) ([]models.ProductCategory, error) {
	var result = make([]models.ProductCategory, 0)

	err := p.db.WithContext(ctx).Find(&result).Error
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (p ProductCategoryRepository) GetByCode(ctx context.Context, code string) (*models.ProductCategory, error) {
	var result models.ProductCategory

	err := p.db.WithContext(ctx).Where("code = ?", code).First(&result).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &result, nil
}
