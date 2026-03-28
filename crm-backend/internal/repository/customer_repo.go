package repository

import (
	"sync"
	"time"

	"crm-backend/internal/model"
)

type CustomerRepository struct {
	data   map[int64]*model.Customer
	lock   sync.RWMutex
	nextID int64
}

func NewCustomerRepository() *CustomerRepository {
	return &CustomerRepository{
		data:   make(map[int64]*model.Customer),
		nextID: 1,
	}
}

func (r *CustomerRepository) Create(c *model.Customer) *model.Customer {
	r.lock.Lock()
	defer r.lock.Unlock()

	c.ID = r.nextID
	r.nextID++
	now := time.Now()
	c.CreatedAt = now
	c.UpdatedAt = now

	r.data[c.ID] = c
	return c
}

func (r *CustomerRepository) List() []*model.Customer {
	r.lock.RLock()
	defer r.lock.RUnlock()

	list := make([]*model.Customer, 0)
	for _, v := range r.data {
		list = append(list, v)
	}
	return list
}

func (r *CustomerRepository) GetByID(id int64) (*model.Customer, bool) {
	r.lock.RLock()
	defer r.lock.RUnlock()

	c, ok := r.data[id]
	return c, ok
}

func (r *CustomerRepository) Update(id int64, c *model.Customer) (*model.Customer, bool) {
	r.lock.Lock()
	defer r.lock.Unlock()

	old, ok := r.data[id]
	if !ok {
		return nil, false
	}

	c.ID = id
	c.CreatedAt = old.CreatedAt
	c.UpdatedAt = time.Now()

	r.data[id] = c
	return c, true
}

func (r *CustomerRepository) Delete(id int64) bool {
	r.lock.Lock()
	defer r.lock.Unlock()

	_, ok := r.data[id]
	if !ok {
		return false
	}

	delete(r.data, id)
	return true
}
