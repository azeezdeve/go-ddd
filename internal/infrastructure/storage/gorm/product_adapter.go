package gorm

import (
	"context"
	"github.com/mytheresa/go-hiring-challenge/internal/domain/product"
	"github.com/mytheresa/go-hiring-challenge/internal/infrastructure/storage/gorm/models"
	"gorm.io/gorm"
)

type ProductAdapter struct {
	repo IProductRepository
}

func NewProductAdapter(db *gorm.DB) product.Repository {
	return &ProductAdapter{
		repo: NewProductsRepository(db),
	}
}

func (p ProductAdapter) GetAllProducts(ctx context.Context, offset int, limit int, filter product.Filter) ([]product.Product, int64, error) {
	var result []product.Product

	res, total, err := p.repo.GetAllProducts(ctx, offset, limit, Filter{MaxPrice: filter.MaxPrice})
	if err != nil {
		return nil, 0, err
	}

	for _, r := range res {
		result = append(result, ProductModelToEntity(r))
	}

	return result, total, nil
}

func (p ProductAdapter) GetProductsByCategory(ctx context.Context, category string, offset int, limit int, filter product.Filter) ([]product.Product, int64, error) {
	var result []product.Product

	res, total, err := p.repo.GetProductByCategory(ctx, category, offset, limit, Filter{MaxPrice: filter.MaxPrice})
	if err != nil {
		return nil, 0, err
	}

	for _, r := range res {
		result = append(result, ProductModelToEntity(r))
	}

	return result, total, nil
}

func ProductModelToEntity(p models.Product) product.Product {
	pdt := product.NewProduct(p.ID, p.Code, p.Category.Name, p.Category.Code, p.Price.InexactFloat64())
	for _, v := range p.Variants {
		pdt.AddVarient(v.ID, v.ProductID, v.Name, v.SKU, v.Price.InexactFloat64())
	}

	return pdt
}
