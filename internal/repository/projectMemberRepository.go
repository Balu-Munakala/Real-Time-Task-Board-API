package repository

import (
	"database/sql"

	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/dto"
	apperror "github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/error"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ProjectMemberRepository struct {
	db *sql.DB
}

func NewProjectMemberRepository(ldb *sql.DB) *ProjectMemberRepository {
	return &ProjectMemberRepository{db: ldb}
}

func (r *ProjectMemberRepository) ListProjectMembers(ctx *gin.Context, puuid uuid.UUID) (*[]dto.ProjectMemberResponse, error) {
	query := `SELECT id, project_id, user_id, role, joined_at 
				FROM project_members
				WHERE project_id = $1`

	resp, err := r.db.QueryContext(ctx, query, puuid)
	if err != nil || resp.Err() != nil {
		return nil, err
	}

	var list []dto.ProjectMemberResponse
	for resp.Next() {
		pm := dto.ProjectMemberResponse{}
		resp.Scan(&pm.Id, &pm.ProjectId, &pm.UserId, &pm.Role, &pm.JoinedAt)
		list = append(list, pm)
	}
	return &list, nil
}

func (r *ProjectMemberRepository) GetProjectMemberById(ctx *gin.Context, uid, pid uuid.UUID) (*dto.ProjectMemberResponse, error) {
	query := `SELECT id, project_id, user_id, role, joined_at 
				FROM project_members
				WHERE user_id = $1 AND project_id = $2`

	resp := dto.ProjectMemberResponse{}
	if err := r.db.QueryRowContext(ctx, query, uid, pid).Scan(&resp.Id, &resp.ProjectId, &resp.UserId, &resp.Role, &resp.JoinedAt); err != nil {
		return nil, err
	}
	// fmt.Println(query, " ", uid, " ", pid)
	// fmt.Println("resp: ", resp)
	return &resp, nil
}

func (r *ProjectMemberRepository) AddProjectMembers(ctx *gin.Context, pid uuid.UUID, req dto.AddProjectMemberRequest) (*dto.ProjectMemberResponse, error) {
	query := `INSERT INTO project_members (project_id, user_id, role) 
				VALUES ($1, $2, $3)
				RETURNING 
					id,
					user_id,
					project_id,
					role, 
					joined_at`

	resp := dto.ProjectMemberResponse{}
	if err := r.db.QueryRowContext(ctx, query, pid, req.UserId, req.Role).Scan(&resp.Id, &resp.UserId, &resp.ProjectId, &resp.Role, &resp.JoinedAt); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (r *ProjectMemberRepository) EditProjectMemberById(ctx *gin.Context, uid, pid uuid.UUID, role *dto.ProjectMemberRoleRequest) (*dto.ProjectMemberResponse, error) {
	if role == nil {
		return nil, apperror.ErrNoFields
	}
	query := `UPDATE project_members SET role = $1 
				WHERE user_id = $2 AND project_id = $3
				RETURNING
					id,
					user_id,
					project_id,
					role,
					joined_at`

	resp := dto.ProjectMemberResponse{}
	if err := r.db.QueryRowContext(ctx, query, role.Role, uid, pid).Scan(&resp.Id, &resp.UserId, &resp.ProjectId, &resp.Role, &resp.JoinedAt); err != nil {
		return nil, err
	}

	return &resp, nil
}

func (r *ProjectMemberRepository) RemoveProjectMemberById(ctx *gin.Context, uid, pid uuid.UUID) error {
	query := `DELETE FROM project_members
				WHERE user_id = $1 AND project_id = $2`

	res, err := r.db.ExecContext(ctx, query, uid, pid)
	if err != nil {
		return err
	}
	ra, err := res.RowsAffected()
	if ra == 0 || err != nil {
		return apperror.ErrNoRowsInserted
	}
	return nil
}
