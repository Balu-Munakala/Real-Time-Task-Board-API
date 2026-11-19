package repository

import (
	"database/sql"
)

type Repository struct {
	AuthRepo *AuthRepository
	UserRepo *UserRepository
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		AuthRepo: NewAuthRepository(db),
		UserRepo: NewUserRepository(db),
	}
}
