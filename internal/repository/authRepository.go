package repository

import (
	"database/sql"

	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/dto"
	"github.com/gin-gonic/gin"
)

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(pgdb *sql.DB) *AuthRepository {
	return &AuthRepository{db: pgdb}
}

func (r *AuthRepository) RegisterUser(ctx *gin.Context, req dto.CreateUserRequest) (*dto.UserResponse, error) {
	query := `INSERT INTO users(
		username,
		name,
		email,
		role,
		password_hash
				)
				VALUES($1, $2, $3, $4, $5)
				RETURNING
				id,
				username,
				name,
				email,
				role,
				created_at
				`

	var res dto.UserResponse
	err := r.db.QueryRowContext(ctx, query, req.Username, req.Name, req.Email, req.Role, req.Password).Scan(&res.Id, &res.Username, &res.Name, &res.Email, &res.Role, &res.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *AuthRepository) Login(ctx *gin.Context, req dto.LoginRequest) (*dto.LoginResponse, error) {
	var res dto.LoginResponse
	query := `SELECT id, username, email, role, password_hash FROM users WHERE username = $1`
	err := r.db.QueryRowContext(ctx, query, req.Username).Scan(&res.Id, &res.Username, &res.Email, &res.Role, &res.Password)
	if err != nil {
		return nil, err
	}
	return &res, nil
}
