package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/clustercare/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("data tidak ditemukan")

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) CreateResidentWithUnit(ctx context.Context, user *models.User, clusterID uuid.UUID, block, houseNumber string) (*models.Unit, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	err = tx.QueryRow(ctx, `
		INSERT INTO users (full_name, email, phone, password_hash, role, is_active)
		VALUES ($1, $2, $3, $4, $5, TRUE)
		RETURNING id, created_at
	`, user.FullName, user.Email, user.Phone, user.PasswordHash, models.RoleResident).Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		return nil, err
	}

	var unit models.Unit
	err = tx.QueryRow(ctx, `
		INSERT INTO units (cluster_id, block, house_number, resident_id)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (cluster_id, block, house_number)
		DO UPDATE SET resident_id = EXCLUDED.resident_id, updated_at = NOW()
		WHERE units.resident_id IS NULL
		RETURNING id, cluster_id, block, house_number, resident_id
	`, clusterID, block, houseNumber, user.ID).Scan(&unit.ID, &unit.ClusterID, &unit.Block, &unit.HouseNumber, &unit.ResidentID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("unit rumah tersebut sudah terdaftar oleh akun lain")
		}
		return nil, err
	}

	if err := tx.QueryRow(ctx, `SELECT name FROM clusters WHERE id = $1`, clusterID).Scan(&unit.ClusterName); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &unit, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var u models.User
	err := r.pool.QueryRow(ctx, `
		SELECT u.id, u.full_name, u.email, u.phone, u.password_hash, u.role, u.department_id, d.name, u.is_active, u.created_at
		FROM users u
		LEFT JOIN departments d ON d.id = u.department_id
		WHERE LOWER(u.email) = LOWER($1)
	`, email).Scan(&u.ID, &u.FullName, &u.Email, &u.Phone, &u.PasswordHash, &u.Role, &u.DepartmentID, &u.DepartmentName, &u.IsActive, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) FindByIDWithUnit(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var u models.User
	err := r.pool.QueryRow(ctx, `
		SELECT u.id, u.full_name, u.email, u.phone, u.password_hash, u.role, u.department_id, d.name, u.is_active, u.created_at
		FROM users u
		LEFT JOIN departments d ON d.id = u.department_id
		WHERE u.id = $1
	`, id).Scan(&u.ID, &u.FullName, &u.Email, &u.Phone, &u.PasswordHash, &u.Role, &u.DepartmentID, &u.DepartmentName, &u.IsActive, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	var unit models.Unit
	err = r.pool.QueryRow(ctx, `
		SELECT un.id, un.cluster_id, c.name, un.block, un.house_number, un.resident_id
		FROM units un
		JOIN clusters c ON c.id = un.cluster_id
		WHERE un.resident_id = $1
		LIMIT 1
	`, id).Scan(&unit.ID, &unit.ClusterID, &unit.ClusterName, &unit.Block, &unit.HouseNumber, &unit.ResidentID)
	if err == nil {
		u.Unit = &unit
	}
	return &u, nil
}

func (r *UserRepository) SaveResetToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO password_reset_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`, userID, tokenHash, expiresAt)
	return err
}

func (r *UserRepository) ConsumeResetTokenAndUpdatePassword(ctx context.Context, tokenHash, newPasswordHash string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID uuid.UUID
	err = tx.QueryRow(ctx, `
		UPDATE password_reset_tokens
		SET used_at = NOW()
		WHERE token_hash = $1 AND used_at IS NULL AND expires_at > NOW()
		RETURNING user_id
	`, tokenHash).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("tautan reset kata sandi tidak valid atau sudah kedaluwarsa")
		}
		return err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE users SET password_hash = $1, updated_at = NOW() WHERE id = $2
	`, newPasswordHash, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
