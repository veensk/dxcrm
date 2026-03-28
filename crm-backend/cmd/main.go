package main

import (
	"crm-backend/internal/handler"
	"crm-backend/internal/repository"
	"crm-backend/internal/router"
	"crm-backend/internal/service"
)

func main() {
	repo := repository.NewCustomerRepository()
	service := service.NewCustomerService(repo)
	handler := handler.NewCustomerHandler(service)

	r := router.SetupRouter(handler)
	r.Run(":8080")
}
