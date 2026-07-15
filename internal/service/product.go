package service

import (
	"clean-architecture-cache-redis/internal/cache"
	"clean-architecture-cache-redis/internal/dto"
	"clean-architecture-cache-redis/internal/entity"
	"clean-architecture-cache-redis/internal/repository"
	"clean-architecture-cache-redis/pkg"
	"context"
)

type ProductServce interface {
	Create(ctx context.Context, req dto.CreateProductRequest) error
	FindByID(ctx context.Context, ID uint) (*dto.ProductResponse, error)
	Update(ctx context.Context, ID uint, req dto.CreateProductRequest) error
}

type productservice struct {
	repo  repository.ProductRepository
	cache cache.Cache
}

func NewProuctService(repo repository.ProductRepository, cache cache.Cache) ProductServce {
	return &productservice{repo: repo}
}

func (s *productservice) Create(ctx context.Context, req dto.CreateProductRequest) error {
	product := entity.Product{
		Name:  req.Name,
		Price: req.Price,
	}
	return s.repo.Create(ctx, &product)
}

func (s *productservice) FindByID(ctx context.Context, ID uint) (*dto.ProductResponse, error) {
	key := cache.ProductKey(ID)
	var prod entity.Product

	// ambil dari redis

	err := s.cache.Get(ctx, key, &prod)
	if err == nil {
		return pkg.MapperProductResponse(&prod), nil
	}

	// miss cache
	prodById, err := s.repo.FindByID(ctx, ID)
	if err != nil {
		return nil, err
	}
	_ = s.cache.Set(ctx, key, prodById, cache.ProductTTL)
	return pkg.MapperProductResponse(prodById), nil
}

func (s *productservice) Update(ctx context.Context, ID uint, req dto.CreateProductRequest) error {
	// cari prod

	prodById, err := s.repo.FindByID(ctx, ID)
	if err != nil {
		return err
	}
	prodById.Name = req.Name
	prodById.Price = req.Price

	// update prod

	err = s.repo.Update(ctx, prodById)
	if err != nil {
		return err
	}

	// cache invalidation
	_ = s.cache.Delete(ctx, cache.ProductKey(ID))
	return nil
}
