package repository

import (
	"database/sql"
)

type Repository struct {
	AuthRepo    *AuthRepository
	UserRepo    *UserRepository
	ProjectRepo *ProjectRepository
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		AuthRepo:    NewAuthRepository(db),
		UserRepo:    NewUserRepository(db),
		ProjectRepo: NewProjectRepository(db),
	}
}
