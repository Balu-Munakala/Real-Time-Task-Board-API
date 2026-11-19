package repository

import (
	"database/sql"

	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/dto"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(pgdb *sql.DB) *UserRepository {
	return &UserRepository{db: pgdb}
}

func (r *UserRepository) GetUserByUsername(uname string, user *dto.UserResponse) error {
	err := r.db.QueryRow("SELECT id, username, name, email, role, created_at FROM users where username = $1", uname).Scan(&user.Id, &user.Username, &user.Name, &user.Email, &user.Role, &user.CreatedAt)
	if err != nil {
		return err
	}
	return nil
}
