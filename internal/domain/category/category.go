package category

import (
	"errors"
)

var ErrInvalidCategory = errors.New("invalid category")

type Category struct {
	id   uint
	name string
	code string
}

func (c Category) Name() string { return c.name }
func (c Category) Code() string { return c.code }
func (c Category) ID() uint     { return c.id }

func New(name, code string) (Category, error) {
	if code == "" || name == "" {
		return Category{}, ErrInvalidCategory
	}

	return Category{
		name: name,
		code: code,
	}, nil
}

func NewCategory(id uint, name, code string) Category {
	return Category{
		id:   id,
		name: name,
		code: code,
	}
}
