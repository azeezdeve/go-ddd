package product

import "context"

type Filter struct {
	MaxPrice *float64
}

type Repository interface {
	GetAllProducts(ctx context.Context, offset int, limit int, filter Filter) ([]Product, int64, error)
	GetProductsByCategory(ctx context.Context, category string, offset int, limit int, filter Filter) ([]Product, int64, error)
}
