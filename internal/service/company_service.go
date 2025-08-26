package service

import "my-ecommerce/internal/model"
import "my-ecommerce/internal/repository"

type CompanyService interface {
	GetAll() []model.Company
	GetByID(id int) (*model.Company, error)
	Create(c model.Company) model.Company
}

type companyService struct {
	repo repository.CompanyRepository
}

func NewCompanyService(repo repository.CompanyRepository) CompanyService {
	return &companyService{repo: repo}
}

func (s *companyService) GetAll() []model.Company {
	return s.repo.GetAll()
}

func (s *companyService) GetByID(id int) (*model.Company, error) {
	return s.repo.GetByID(id)
}

func (s *companyService) Create(c model.Company) model.Company {
	return s.repo.Create(c)
}
