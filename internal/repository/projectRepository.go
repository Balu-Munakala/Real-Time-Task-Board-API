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

type ProjectRepository struct {
	db *sql.DB
}

func NewProjectRepository(pgdb *sql.DB) *ProjectRepository {
	return &ProjectRepository{db: pgdb}
}

func (r *ProjectRepository) GetAllProjects(ctx *gin.Context) ([]dto.ProjectResponse, error) {
	query := `SELECT id, name, key, description, created_by, created_at FROM projects`
	res, err := r.db.QueryContext(ctx, query)
	if err != nil || res.Err() != nil {
		return nil, err
	}
	var projects []dto.ProjectResponse
	for res.Next() {
		var p dto.ProjectResponse
		err := res.Scan(&p.Id, &p.Name, &p.Key, &p.Description, &p.CreatedBy, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	return projects, nil
}

func (r *ProjectRepository) GetProjectById(ctx *gin.Context, puuid uuid.UUID) (*dto.ProjectResponse, error) {
	query := `SELECT id, name, key, description, created_by, created_at
				FROM projects 
				WHERE id = $1`

	var project dto.ProjectResponse
	err := r.db.QueryRowContext(ctx, query, puuid).Scan(&project.Id, &project.Name, &project.Key, &project.Description, &project.CreatedBy, &project.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &project, nil
}

func (r *ProjectRepository) CreateProject(ctx *gin.Context, project dto.ProjectRequest, userId uuid.UUID) error {
	query := `INSERT INTO projects ("name", "key", "description", "created_by") VALUES ($1, $2, $3, $4)`
	res, err := r.db.ExecContext(ctx, query, project.Name, project.Key, project.Description, userId)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return apperror.ErrNoRowsInserted
	}
	return nil
}

func (r *ProjectRepository) EditProjectById(ctx *gin.Context, project dto.ProjectRequest, id uuid.UUID) (*dto.UpdateProjectResponose, error) {
	i := 1
	var setClause []string
	var arguments []any

	if project.Name != nil {
		setClause = append(setClause, fmt.Sprintf("name = $%d", i))
		arguments = append(arguments, *project.Name)
		i++
	}
	if project.Key != nil {
		setClause = append(setClause, fmt.Sprintf("key = $%d", i))
		arguments = append(arguments, *project.Key)
		i++
	}
	if project.Description != nil {
		setClause = append(setClause, fmt.Sprintf("description = $%d", i))
		arguments = append(arguments, *project.Description)
		i++
	}

	if setClause == nil {
		return nil, apperror.ErrNoFields
	}

	query := fmt.Sprintf("UPDATE projects SET %s WHERE id = $%d RETURNING id, name, key, description, created_by, updated_at", strings.Join(setClause, ", "), i)
	arguments = append(arguments, id)

	var res dto.UpdateProjectResponose
	err := r.db.QueryRowContext(ctx, query, arguments...).Scan(&res.Id, &res.Name, &res.Key, &res.Description, &res.CreatedBy, &res.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *ProjectRepository) DeleteProjectById(ctx *gin.Context, id uuid.UUID) error {
	query := `DELETE FROM projects WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)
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
