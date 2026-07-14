package repository

import (
	"clean-architecture-cache-redis/internal/entity"
	"context"

	"gorm.io/gorm"
)

type ProductRepository interface {
	FindByID(ctx context.Context, ID uint) (*entity.Product, error)
	Create(ctx context.Context, Product *entity.Product) error
	Update(ctx context.Context, product *entity.Product) error
}

type productRepository struct {
	DB *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{DB: db}
}

func (r *productRepository) FindByID(ctx context.Context, ID uint) (*entity.Product, error) {
	var product entity.Product
	err := r.DB.WithContext(ctx).First(&product, ID).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepository) Create(ctx context.Context, Product *entity.Product) error {
	err := r.DB.WithContext(ctx).Create(Product).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *productRepository) Update(ctx context.Context, product *entity.Product) error {
	return r.DB.WithContext(ctx).Save(product).Error
}
