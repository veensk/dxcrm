package model

import "time"

type CustomerStatus string

const (
	StatusPotential CustomerStatus = "potential"
	StatusLead      CustomerStatus = "lead"
	StatusCustomer  CustomerStatus = "customer"
)

type Customer struct {
	ID        int64          `json:"id"`
	Name      string         `json:"name"`
	Phone     string         `json:"phone"`
	Email     string         `json:"email"`
	Company   string         `json:"company"`
	Address   string         `json:"address"`
	Status    CustomerStatus `json:"status"`
	Notes     string         `json:"notes"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
}
