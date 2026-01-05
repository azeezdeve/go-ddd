package models

import "time"

type ProductCategory struct {
	ID        uint      `json:"id" gorm:"primary_key;column:id"`
	Code      string    `json:"code" gorm:"uniqueIndex;not null"`
	Name      string    `json:"name" gorm:"not null"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (*ProductCategory) TableName() string {
	return "product_categories"
}
