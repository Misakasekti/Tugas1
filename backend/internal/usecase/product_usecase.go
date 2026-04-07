package usecase

import (
	"context"
	"errors"

	"backend/internal/domain"
)

type productUsecase struct {
	productRepo domain.ProductRepository
}

func NewProductUsecase(repo domain.ProductRepository) domain.ProductUsecase {
	return &productUsecase{
		productRepo: repo,
	}
}

func (u *productUsecase) CreateProduct(ctx context.Context, product *domain.Product) error {
	if product.Name == "" || product.Price <= 0 {
		return errors.New("invalid product data")
	}
	return u.productRepo.Create(ctx, product)
}

func (u *productUsecase) GetProductByID(ctx context.Context, id int64) (*domain.Product, error) {
	if id <= 0 {
		return nil, errors.New("invalid id")
	}
	return u.productRepo.GetByID(ctx, id)
}

func (u *productUsecase) ListProducts(ctx context.Context) ([]*domain.Product, error) {
	return u.productRepo.List(ctx)
}

func (u *productUsecase) UpdateProduct(ctx context.Context, product *domain.Product) error {
	if product.ID <= 0 {
		return errors.New("invalid id")
	}
	if product.Name == "" || product.Price <= 0 {
		return errors.New("invalid product data")
	}
	return u.productRepo.Update(ctx, product)
}

func (u *productUsecase) DeleteProduct(ctx context.Context, id int64) error {
	if id <= 0 {
		return errors.New("invalid id")
	}
	return u.productRepo.Delete(ctx, id)
}
