package service

import (
	"errors"
	"golang.org/x/crypto/bcrypt"
	"my-ecommerce/internal/model"
	"my-ecommerce/internal/repository"
)

type UserService interface {
	Create(user model.User) (model.User, error)
	GetAll() []model.User
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) GetAll() []model.User {
	return s.repo.GetAll()
}

func (s *userService) Create(user model.User) (model.User, error) {
	// เช็ก email ซ้ำ
	existing, _ := s.repo.GetByEmail(user.Email)
	if existing != nil {
		return model.User{}, errors.New("email already exists")
	}

	// เช็ก username ซ้ำ
	existingByUser, _ := s.repo.GetByUsername(user.Username)
	if existingByUser != nil {
		return model.User{}, errors.New("username already exists")
	}

	// hash password ด้วย bcrypt
	hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return model.User{}, err
	}
	user.Password = string(hashed)

	// ผ่านทุกอย่าง → save
	created := s.repo.Create(user)
	return created, nil
}
