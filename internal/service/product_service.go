package service

import (
	"ecom/internal/model"
	"ecom/internal/repository"
	"errors"
)

type ProductService struct {
	repo *repository.ProductRepo
}

func NewProductService(repo *repository.ProductRepo) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) CreateProduct(product *model.Product) error {
	if product.Name == "" {
		return errors.New("product name is required")
	}
	if product.Price <= 0 {
		return errors.New("price must be greater than zero")
	}
	// default availability
	product.Availability = true

	return s.repo.Create(product)
}

func (s *ProductService) GetProduct(id int) (*model.Product, error) {
	return s.repo.FindByID(id)
}
