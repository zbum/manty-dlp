package tenant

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

func (r *Repository) Create(ctx context.Context, tenant *models.Tenant) error {
	query := `
		INSERT INTO tenants (uuid, name, api_key, api_key_hash, status, plan,
			daily_scan_limit, monthly_scan_limit, max_custom_rules, contact_email, webhook_url)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := r.db.ExecContext(ctx, query,
		tenant.UUID,
		tenant.Name,
		tenant.APIKey,
		tenant.APIKeyHash,
		tenant.Status,
		tenant.Plan,
		tenant.DailyScanLimit,
		tenant.MonthlyScanLimit,
		tenant.MaxCustomRules,
		tenant.ContactEmail,
		tenant.WebhookURL,
	)
	if err != nil {
		return fmt.Errorf("failed to create tenant: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	tenant.ID = uint64(id)

	return nil
}

func (r *Repository) GetByID(ctx context.Context, id uint64) (*models.Tenant, error) {
	var tenant models.Tenant
	query := `SELECT * FROM tenants WHERE id = ? AND deleted_at IS NULL`

	if err := r.db.GetContext(ctx, &tenant, query, id); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get tenant by id: %w", err)
	}

	return &tenant, nil
}

func (r *Repository) GetByUUID(ctx context.Context, uuid string) (*models.Tenant, error) {
	var tenant models.Tenant
	query := `SELECT * FROM tenants WHERE uuid = ? AND deleted_at IS NULL`

	if err := r.db.GetContext(ctx, &tenant, query, uuid); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get tenant by uuid: %w", err)
	}

	return &tenant, nil
}

func (r *Repository) GetByAPIKey(ctx context.Context, apiKey string) (*models.Tenant, error) {
	var tenant models.Tenant
	query := `SELECT * FROM tenants WHERE api_key = ? AND deleted_at IS NULL`

	if err := r.db.GetContext(ctx, &tenant, query, apiKey); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get tenant by api key: %w", err)
	}

	return &tenant, nil
}

func (r *Repository) List(ctx context.Context, page, limit int, status string, search string) ([]*models.Tenant, int64, error) {
	var tenants []*models.Tenant
	var total int64

	offset := (page - 1) * limit

	countQuery := `SELECT COUNT(*) FROM tenants WHERE deleted_at IS NULL`
	listQuery := `SELECT * FROM tenants WHERE deleted_at IS NULL`

	args := []interface{}{}

	if status != "" {
		countQuery += ` AND status = ?`
		listQuery += ` AND status = ?`
		args = append(args, status)
	}

	if search != "" {
		countQuery += ` AND (name LIKE ? OR uuid LIKE ?)`
		listQuery += ` AND (name LIKE ? OR uuid LIKE ?)`
		searchPattern := "%" + search + "%"
		args = append(args, searchPattern, searchPattern)
	}

	if err := r.db.GetContext(ctx, &total, countQuery, args...); err != nil {
		return nil, 0, fmt.Errorf("failed to count tenants: %w", err)
	}

	listQuery += ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	listArgs := append(args, limit, offset)

	if err := r.db.SelectContext(ctx, &tenants, listQuery, listArgs...); err != nil {
		return nil, 0, fmt.Errorf("failed to list tenants: %w", err)
	}

	return tenants, total, nil
}

func (r *Repository) Update(ctx context.Context, tenant *models.Tenant) error {
	query := `
		UPDATE tenants SET
			name = ?,
			status = ?,
			plan = ?,
			daily_scan_limit = ?,
			monthly_scan_limit = ?,
			max_custom_rules = ?,
			contact_email = ?,
			webhook_url = ?,
			updated_at = NOW()
		WHERE id = ? AND deleted_at IS NULL`

	_, err := r.db.ExecContext(ctx, query,
		tenant.Name,
		tenant.Status,
		tenant.Plan,
		tenant.DailyScanLimit,
		tenant.MonthlyScanLimit,
		tenant.MaxCustomRules,
		tenant.ContactEmail,
		tenant.WebhookURL,
		tenant.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update tenant: %w", err)
	}

	return nil
}

func (r *Repository) UpdateAPIKey(ctx context.Context, id uint64, apiKey, apiKeyHash string) error {
	query := `UPDATE tenants SET api_key = ?, api_key_hash = ?, updated_at = NOW() WHERE id = ?`

	_, err := r.db.ExecContext(ctx, query, apiKey, apiKeyHash, id)
	if err != nil {
		return fmt.Errorf("failed to update api key: %w", err)
	}

	return nil
}

func (r *Repository) SoftDelete(ctx context.Context, id uint64) error {
	query := `UPDATE tenants SET status = 'deleted', deleted_at = NOW(), updated_at = NOW() WHERE id = ?`

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to soft delete tenant: %w", err)
	}

	return nil
}

func (r *Repository) InitDefaultRuleSettings(ctx context.Context, tenantID uint64) error {
	query := `
		INSERT INTO tenant_rule_settings (tenant_id, system_rule_id, is_enabled)
		SELECT ?, id, TRUE FROM system_rules WHERE is_active = TRUE`

	_, err := r.db.ExecContext(ctx, query, tenantID)
	if err != nil {
		return fmt.Errorf("failed to init default rule settings: %w", err)
	}

	return nil
}

func (r *Repository) Count(ctx context.Context) (int64, error) {
	var count int64
	query := `SELECT COUNT(*) FROM tenants WHERE deleted_at IS NULL`
	if err := r.db.GetContext(ctx, &count, query); err != nil {
		return 0, fmt.Errorf("failed to count tenants: %w", err)
	}
	return count, nil
}

func (r *Repository) CountByStatus(ctx context.Context, status string) (int64, error) {
	var count int64
	query := `SELECT COUNT(*) FROM tenants WHERE deleted_at IS NULL AND status = ?`
	if err := r.db.GetContext(ctx, &count, query, status); err != nil {
		return 0, fmt.Errorf("failed to count tenants by status: %w", err)
	}
	return count, nil
}

func (r *Repository) GetByName(ctx context.Context, name string) (*models.Tenant, error) {
	var tenant models.Tenant
	query := `SELECT * FROM tenants WHERE name = ? AND deleted_at IS NULL`

	if err := r.db.GetContext(ctx, &tenant, query, name); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get tenant by name: %w", err)
	}

	return &tenant, nil
}
