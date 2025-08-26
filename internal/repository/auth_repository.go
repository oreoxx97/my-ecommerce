package repository

import "my-ecommerce/internal/errors"

type AuthRepository interface {
	ValidateUser(username, password string) error
}

type authRepository struct{}

func NewAuthRepository() AuthRepository {
	return &authRepository{}
}

func (r *authRepository) ValidateUser(username, password string) error {
	// mock user
	if username == "admin" && password == "1234" {
		return nil
	}
	return errors.ErrInvalidCredential
}
