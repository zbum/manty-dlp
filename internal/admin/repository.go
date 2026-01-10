package admin

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"

	"manty-dlp/models"
)

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, admin *models.Admin) error {
	query := `
		INSERT INTO admins (email, password_hash, name, role, tenant_id, status)
		VALUES (?, ?, ?, ?, ?, ?)`

	result, err := r.db.ExecContext(ctx, query,
		admin.Email,
		admin.PasswordHash,
		admin.Name,
		admin.Role,
		admin.TenantID,
		admin.Status,
	)
	if err != nil {
		return fmt.Errorf("failed to create admin: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	admin.ID = uint64(id)

	return nil
}

func (r *Repository) GetByID(ctx context.Context, id uint64) (*models.Admin, error) {
	var admin models.Admin
	query := `SELECT * FROM admins WHERE id = ?`

	if err := r.db.GetContext(ctx, &admin, query, id); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get admin by id: %w", err)
	}

	return &admin, nil
}

func (r *Repository) GetByEmail(ctx context.Context, email string) (*models.Admin, error) {
	var admin models.Admin
	query := `SELECT * FROM admins WHERE email = ?`

	if err := r.db.GetContext(ctx, &admin, query, email); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get admin by email: %w", err)
	}

	return &admin, nil
}

func (r *Repository) List(ctx context.Context, limit, offset int) ([]*models.Admin, int64, error) {
	var admins []*models.Admin
	var total int64

	countQuery := `SELECT COUNT(*) FROM admins`
	if err := r.db.GetContext(ctx, &total, countQuery); err != nil {
		return nil, 0, fmt.Errorf("failed to count admins: %w", err)
	}

	listQuery := `SELECT * FROM admins ORDER BY created_at DESC LIMIT ? OFFSET ?`
	if err := r.db.SelectContext(ctx, &admins, listQuery, limit, offset); err != nil {
		return nil, 0, fmt.Errorf("failed to list admins: %w", err)
	}

	return admins, total, nil
}

func (r *Repository) ListByTenantID(ctx context.Context, tenantID uint64) ([]*models.Admin, error) {
	var admins []*models.Admin
	query := `SELECT * FROM admins WHERE tenant_id = ? ORDER BY created_at DESC`

	if err := r.db.SelectContext(ctx, &admins, query, tenantID); err != nil {
		return nil, fmt.Errorf("failed to list admins by tenant: %w", err)
	}

	return admins, nil
}

func (r *Repository) Update(ctx context.Context, admin *models.Admin) error {
	query := `
		UPDATE admins SET
			email = ?,
			password_hash = ?,
			name = ?,
			role = ?,
			tenant_id = ?,
			status = ?,
			updated_at = NOW()
		WHERE id = ?`

	_, err := r.db.ExecContext(ctx, query,
		admin.Email,
		admin.PasswordHash,
		admin.Name,
		admin.Role,
		admin.TenantID,
		admin.Status,
		admin.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update admin: %w", err)
	}

	return nil
}

func (r *Repository) UpdateLastLogin(ctx context.Context, id uint64) error {
	query := `UPDATE admins SET last_login_at = NOW(), updated_at = NOW() WHERE id = ?`

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to update last login: %w", err)
	}

	return nil
}

func (r *Repository) Delete(ctx context.Context, id uint64) error {
	query := `DELETE FROM admins WHERE id = ?`

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete admin: %w", err)
	}

	return nil
}

func (r *Repository) Count(ctx context.Context) (int64, error) {
	var count int64
	query := `SELECT COUNT(*) FROM admins`
	if err := r.db.GetContext(ctx, &count, query); err != nil {
		return 0, fmt.Errorf("failed to count admins: %w", err)
	}
	return count, nil
}

func (r *Repository) CountByRole(ctx context.Context, role models.AdminRole) (int64, error) {
	var count int64
	query := `SELECT COUNT(*) FROM admins WHERE role = ?`
	if err := r.db.GetContext(ctx, &count, query, role); err != nil {
		return 0, fmt.Errorf("failed to count admins by role: %w", err)
	}
	return count, nil
}
