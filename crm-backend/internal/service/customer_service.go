package service

import (
	"crm-backend/internal/model"
	"crm-backend/internal/repository"
)

type CustomerService struct {
	repo *repository.CustomerRepository
}

func NewCustomerService(r *repository.CustomerRepository) *CustomerService {
	return &CustomerService{repo: r}
}

func (s *CustomerService) Create(c *model.Customer) *model.Customer {
	return s.repo.Create(c)
}

func (s *CustomerService) List() []*model.Customer {
	return s.repo.List()
}

func (s *CustomerService) Get(id int64) (*model.Customer, bool) {
	return s.repo.GetByID(id)
}

func (s *CustomerService) Update(id int64, c *model.Customer) (*model.Customer, bool) {
	return s.repo.Update(id, c)
}

func (s *CustomerService) Delete(id int64) bool {
	return s.repo.Delete(id)
}
