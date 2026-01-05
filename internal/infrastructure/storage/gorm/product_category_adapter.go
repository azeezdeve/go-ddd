package gorm

import (
	"context"
	"github.com/mytheresa/go-hiring-challenge/internal/domain/category"
	"github.com/mytheresa/go-hiring-challenge/internal/infrastructure/storage/gorm/models"
	"gorm.io/gorm"
)

type ProductCategoryAdapter struct {
	repo IProductCategoryRepository
}

func NewProductCategoryAdapter(db *gorm.DB) category.Repository {
	return &ProductCategoryAdapter{
		repo: NewProductCategoryRepository(db),
	}
}

// Create persists a new category
func (r *ProductCategoryAdapter) Create(ctx context.Context, c category.Category) (*category.Category, error) {
	model := models.ProductCategory{
		ID:   c.ID(),
		Code: c.Code(),
		Name: c.Name(),
	}

	if err := r.repo.Create(ctx, model); err != nil {
		return nil, err
	}

	return &c, nil
}

func (r *ProductCategoryAdapter) GetAll(ctx context.Context) ([]*category.Category, error) {
	res, err := r.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*category.Category, 0, len(res))
	for _, m := range res {
		cat := category.NewCategory(m.ID, m.Code, m.Name)
		result = append(result, &cat)
	}

	return result, nil
}

func (r *ProductCategoryAdapter) GetByCode(ctx context.Context, code string) (*category.Category, error) {
	res, err := r.repo.GetByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	if res == nil {
		return nil, nil
	}

	resp := category.NewCategory(res.ID, res.Code, res.Name)
	return &resp, nil
}
