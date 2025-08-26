package service

import (
	"my-ecommerce/internal/model"
	"my-ecommerce/internal/repository"
)

type ProductService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) GetProducts() []model.Product {
	return s.repo.GetAll()
}

func (s *ProductService) GetProductByID(id int) (*model.Product, bool) {
	return s.repo.GetByID(id)
}

func (s *ProductService) CreateProduct(product model.Product) model.Product {
	return s.repo.Create(product)
}

func (s *ProductService) UpdateProduct(id int, product model.Product) (*model.Product, bool) {
	return s.repo.Update(id, product)
}

func (s *ProductService) DeleteProduct(id int) bool {
	return s.repo.Delete(id)
}
