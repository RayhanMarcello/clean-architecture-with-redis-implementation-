package pkg

import (
	"clean-architecture-cache-redis/internal/dto"
	"clean-architecture-cache-redis/internal/entity"
)

func MapperProductResponse(product *entity.Product) *dto.ProductResponse {
	if product == nil {
		return nil
	}
	return &dto.ProductResponse{
		ID:    product.ID,
		Name:  product.Name,
		Price: product.Price,
	}
}
