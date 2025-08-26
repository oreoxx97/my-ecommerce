package repository

import "my-ecommerce/internal/model"

type CompanyRepository interface {
	GetAll() []model.Company
	GetByID(id int) (*model.Company, error)
	Create(c model.Company) model.Company
}

type memoryCompanyRepo struct {
	companies []model.Company
}

func NewMemoryCompanyRepo() CompanyRepository {
	return &memoryCompanyRepo{
		companies: []model.Company{
			{ID: 1, Name: "ACME Corp", Code: "ACME"},
			{ID: 2, Name: "Globex", Code: "GBX"},
		},
	}
}

func (r *memoryCompanyRepo) GetAll() []model.Company {
	return r.companies
}

func (r *memoryCompanyRepo) GetByID(id int) (*model.Company, error) {
	for _, c := range r.companies {
		if c.ID == id {
			return &c, nil
		}
	}
	return nil, nil
}

func (r *memoryCompanyRepo) Create(c model.Company) model.Company {
	c.ID = len(r.companies) + 1
	r.companies = append(r.companies, c)
	return c
}
