package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/dto"
	apperror "github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/error"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(pgdb *sql.DB) *UserRepository {
	return &UserRepository{db: pgdb}
}

func (r *UserRepository) GetUserByUsername(ctx *gin.Context, uname string) (*dto.UserResponse, error) {
	query := `SELECT id, username, name, email, role, created_at 
				FROM users 
				WHERE username = $1`
	var user dto.UserResponse
	err := r.db.QueryRowContext(ctx, query, uname).Scan(&user.Id, &user.Username, &user.Name, &user.Email, &user.Role, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) EditUserById(ctx *gin.Context, id uuid.UUID, user *dto.UserEditRequest) error {
	setClause := []string{}
	arguments := []any{}
	i := 1

	if user.Username != nil {
		setClause = append(setClause, fmt.Sprintf("username = $%d", i))
		arguments = append(arguments, *user.Username)
		i++
	}
	if user.Name != nil {
		setClause = append(setClause, fmt.Sprintf("name = $%d", i))
		arguments = append(arguments, *user.Name)
		i++
	}
	if user.Email != nil {
		setClause = append(setClause, fmt.Sprintf("email = $%d", i))
		arguments = append(arguments, *user.Email)
		i++
	}

	if setClause == nil {
		return apperror.ErrNoFields
	}
	query := fmt.Sprintf("UPDATE users SET %s WHERE id = $%d", strings.Join(setClause, ", "), i)
	arguments = append(arguments, id)

	res, err := r.db.ExecContext(ctx, query, arguments...)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return apperror.ErrNoRowFound
	}
	return nil
}

func (r *UserRepository) DeleteUserById(ctx *gin.Context, id uuid.UUID) error {
	query := `DELETE FROM users
				WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return apperror.ErrNoRowFound
	}

	return nil
}
