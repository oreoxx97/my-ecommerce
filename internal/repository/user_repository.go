package repository

import (
	"golang.org/x/crypto/bcrypt"
	"my-ecommerce/internal/model"
)

type UserRepository interface {
	GetAll() []model.User
	GetByID(id int) (*model.User, error)
	GetByEmail(email string) (*model.User, error)
	Create(user model.User) model.User
	GetByUsername(username string) (*model.User, error)
}

type memoryUserRepo struct {
	users []model.User
}

func NewMemoryUserRepo() UserRepository {
	passAlice, _ := bcrypt.GenerateFromPassword([]byte("alice123"), bcrypt.DefaultCost)
	passBob, _ := bcrypt.GenerateFromPassword([]byte("bob123"), bcrypt.DefaultCost)

	return &memoryUserRepo{
		users: []model.User{
			{ID: 1, Name: "Alice", Username: "alice01", Email: "alice@example.com", Password: string(passAlice)},
			{ID: 2, Name: "Bob", Username: "bobby", Email: "bob@example.com", Password: string(passBob)},
		},
	}
}

func (r *memoryUserRepo) GetAll() []model.User {
	return r.users
}

func (r *memoryUserRepo) GetByID(id int) (*model.User, error) {
	for _, u := range r.users {
		if u.ID == id {
			return &u, nil
		}
	}
	return nil, nil
}

func (r *memoryUserRepo) GetByEmail(email string) (*model.User, error) {
	for _, u := range r.users {
		if u.Email == email {
			return &u, nil
		}
	}
	return nil, nil
}

func (r *memoryUserRepo) GetByUsername(username string) (*model.User, error) {
	for _, u := range r.users {
		if u.Username == username {
			return &u, nil
		}
	}
	return nil, nil
}

func (r *memoryUserRepo) Create(user model.User) model.User {
	user.ID = len(r.users) + 1
	r.users = append(r.users, user)
	return user
}
