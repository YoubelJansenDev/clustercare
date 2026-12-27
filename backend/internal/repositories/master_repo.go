package repositories

import (
	"context"
	"errors"

	"github.com/clustercare/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MasterRepository struct {
	pool *pgxpool.Pool
}

func NewMasterRepository(pool *pgxpool.Pool) *MasterRepository {
	return &MasterRepository{pool: pool}
}

func (r *MasterRepository) ListClusters(ctx context.Context) ([]models.Cluster, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, code, name, COALESCE(description, ''), is_active
		FROM clusters
		WHERE is_active = TRUE
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Cluster
	for rows.Next() {
		var c models.Cluster
		if err := rows.Scan(&c.ID, &c.Code, &c.Name, &c.Description, &c.IsActive); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *MasterRepository) ClusterExists(ctx context.Context, id uuid.UUID) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM clusters WHERE id = $1 AND is_active = TRUE)`, id).Scan(&exists)
	return exists, err
}

func (r *MasterRepository) ListDepartments(ctx context.Context) ([]models.Department, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, code, name, COALESCE(description, ''), is_active
		FROM departments
		WHERE is_active = TRUE
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Department
	for rows.Next() {
		var d models.Department
		if err := rows.Scan(&d.ID, &d.Code, &d.Name, &d.Description, &d.IsActive); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *MasterRepository) GetDepartmentByID(ctx context.Context, id uuid.UUID) (*models.Department, error) {
	var d models.Department
	err := r.pool.QueryRow(ctx, `
		SELECT id, code, name, COALESCE(description, ''), is_active
		FROM departments WHERE id = $1 AND is_active = TRUE
	`, id).Scan(&d.ID, &d.Code, &d.Name, &d.Description, &d.IsActive)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &d, nil
}
