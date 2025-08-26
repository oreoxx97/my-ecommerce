package repository

import (
	"my-ecommerce/internal/model"
)

type ProductRepository interface {
	GetAll() []model.Product
	GetByID(id int) (*model.Product, bool)
	Create(product model.Product) model.Product
	Update(id int, product model.Product) (*model.Product, bool)
	Delete(id int) bool
}

type memoryProductRepo struct {
	products []model.Product
}

func NewMemoryProductRepo() ProductRepository {
	return &memoryProductRepo{
		products: []model.Product{
			{ID: 1, Name: "Book", Price: 200},
			{ID: 2, Name: "Pen", Price: 20},
		},
	}
}

func (r *memoryProductRepo) GetAll() []model.Product {
	return r.products
}

func (r *memoryProductRepo) GetByID(id int) (*model.Product, bool) {
	for _, p := range r.products {
		if p.ID == id {
			return &p, true
		}
	}
	return nil, false
}

func (r *memoryProductRepo) Create(product model.Product) model.Product {
	product.ID = len(r.products) + 1
	r.products = append(r.products, product)
	return product
}

func (r *memoryProductRepo) Update(id int, product model.Product) (*model.Product, bool) {
	for i, p := range r.products {
		if p.ID == id {
			r.products[i].Name = product.Name
			r.products[i].Price = product.Price
			return &r.products[i], true
		}
	}
	return nil, false
}

func (r *memoryProductRepo) Delete(id int) bool {
	for i, p := range r.products {
		if p.ID == id {
			r.products = append(r.products[:i], r.products[i+1:]...)
			return true
		}
	}
	return false
}
