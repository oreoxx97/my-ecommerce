//go:build wireinject
// +build wireinject

package wire

import (
	"my-ecommerce/internal/handler"
	"my-ecommerce/internal/repository"
	"my-ecommerce/internal/service"

	"github.com/google/wire"
)

// --- Auth ---
func InitializeAuthHandler() *handler.AuthHandler {
	wire.Build(
		repository.NewMemoryUserRepo,     // repo
		repository.NewInMemoryTokenStore, // store
		service.NewAuthService,           // service
		handler.NewAuthHandler,           // handler
	)
	return &handler.AuthHandler{}
}

// --- User ---
func InitializeUserHandler() *handler.UserHandler {
	wire.Build(
		repository.NewMemoryUserRepo, // repo
		service.NewUserService,       // service
		handler.NewUserHandler,       // handler
	)
	return &handler.UserHandler{}
}

// --- Company ---
func InitializeCompanyHandler() *handler.CompanyHandler {
	wire.Build(
		repository.NewMemoryCompanyRepo, // repo
		service.NewCompanyService,       // service
		handler.NewCompanyHandler,       // handler
	)
	return &handler.CompanyHandler{}
}


// --- Product ---
func InitializeProductHandler() *handler.ProductHandler {
	wire.Build(
		repository.NewMemoryProductRepo, // repo
		service.NewProductService,               // service
		handler.NewProductHandler,               // handler
	)
	return &handler.ProductHandler{}
}
