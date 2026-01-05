package category

import "context"

type Repository interface {
	Create(context.Context, Category) (*Category, error)
	GetAll(ctx context.Context) ([]*Category, error)
	GetByCode(ctx context.Context, code string) (*Category, error) // new
}
