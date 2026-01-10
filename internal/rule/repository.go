package rule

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

func (r *Repository) GetAllSystemRules(ctx context.Context) ([]*models.SystemRule, error) {
	var rules []*models.SystemRule
	query := `SELECT * FROM system_rules WHERE is_active = TRUE ORDER BY display_order`

	if err := r.db.SelectContext(ctx, &rules, query); err != nil {
		return nil, fmt.Errorf("failed to get system rules: %w", err)
	}

	return rules, nil
}

func (r *Repository) GetSystemRuleByCode(ctx context.Context, ruleCode string) (*models.SystemRule, error) {
	var rule models.SystemRule
	query := `SELECT * FROM system_rules WHERE rule_code = ? AND is_active = TRUE`

	if err := r.db.GetContext(ctx, &rule, query, ruleCode); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get system rule: %w", err)
	}

	return &rule, nil
}

func (r *Repository) GetTenantRuleSettings(ctx context.Context, tenantID uint64) ([]*models.TenantRuleSetting, error) {
	var settings []*models.TenantRuleSetting
	query := `SELECT * FROM tenant_rule_settings WHERE tenant_id = ?`

	if err := r.db.SelectContext(ctx, &settings, query, tenantID); err != nil {
		return nil, fmt.Errorf("failed to get tenant rule settings: %w", err)
	}

	return settings, nil
}

func (r *Repository) GetTenantRuleSetting(ctx context.Context, tenantID, systemRuleID uint64) (*models.TenantRuleSetting, error) {
	var setting models.TenantRuleSetting
	query := `SELECT * FROM tenant_rule_settings WHERE tenant_id = ? AND system_rule_id = ?`

	if err := r.db.GetContext(ctx, &setting, query, tenantID, systemRuleID); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get tenant rule setting: %w", err)
	}

	return &setting, nil
}

func (r *Repository) UpsertTenantRuleSetting(ctx context.Context, tenantID, systemRuleID uint64, isEnabled bool, confidenceThreshold *float64) error {
	var confThreshold sql.NullFloat64
	if confidenceThreshold != nil {
		confThreshold = sql.NullFloat64{Float64: *confidenceThreshold, Valid: true}
	}

	query := `
		INSERT INTO tenant_rule_settings (tenant_id, system_rule_id, is_enabled, confidence_threshold)
		VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			is_enabled = VALUES(is_enabled),
			confidence_threshold = VALUES(confidence_threshold),
			updated_at = NOW()`

	_, err := r.db.ExecContext(ctx, query, tenantID, systemRuleID, isEnabled, confThreshold)
	if err != nil {
		return fmt.Errorf("failed to upsert tenant rule setting: %w", err)
	}

	return nil
}

func (r *Repository) GetCustomRules(ctx context.Context, tenantID uint64) ([]*models.CustomRule, error) {
	var rules []*models.CustomRule
	query := `SELECT * FROM custom_rules WHERE tenant_id = ? ORDER BY priority, created_at`

	if err := r.db.SelectContext(ctx, &rules, query, tenantID); err != nil {
		return nil, fmt.Errorf("failed to get custom rules: %w", err)
	}

	return rules, nil
}

func (r *Repository) GetEnabledCustomRules(ctx context.Context, tenantID uint64) ([]*models.CustomRule, error) {
	var rules []*models.CustomRule
	query := `SELECT * FROM custom_rules WHERE tenant_id = ? AND is_enabled = TRUE ORDER BY priority, created_at`

	if err := r.db.SelectContext(ctx, &rules, query, tenantID); err != nil {
		return nil, fmt.Errorf("failed to get enabled custom rules: %w", err)
	}

	return rules, nil
}

func (r *Repository) GetCustomRuleByCode(ctx context.Context, tenantID uint64, ruleCode string) (*models.CustomRule, error) {
	var rule models.CustomRule
	query := `SELECT * FROM custom_rules WHERE tenant_id = ? AND rule_code = ?`

	if err := r.db.GetContext(ctx, &rule, query, tenantID, ruleCode); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get custom rule: %w", err)
	}

	return &rule, nil
}

func (r *Repository) CreateCustomRule(ctx context.Context, rule *models.CustomRule) error {
	query := `
		INSERT INTO custom_rules (tenant_id, rule_code, name, description, pattern_regex, pattern_flags,
			confidence, priority, mask_pattern, mask_char, mask_start, mask_end, is_enabled, is_validated)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := r.db.ExecContext(ctx, query,
		rule.TenantID,
		rule.RuleCode,
		rule.Name,
		rule.Description,
		rule.PatternRegex,
		rule.PatternFlags,
		rule.Confidence,
		rule.Priority,
		rule.MaskPattern,
		rule.MaskChar,
		rule.MaskStart,
		rule.MaskEnd,
		rule.IsEnabled,
		rule.IsValidated,
	)
	if err != nil {
		return fmt.Errorf("failed to create custom rule: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	rule.ID = uint64(id)

	return nil
}

func (r *Repository) UpdateCustomRule(ctx context.Context, rule *models.CustomRule) error {
	query := `
		UPDATE custom_rules SET
			name = ?,
			description = ?,
			pattern_regex = ?,
			pattern_flags = ?,
			confidence = ?,
			priority = ?,
			mask_pattern = ?,
			mask_char = ?,
			mask_start = ?,
			mask_end = ?,
			is_enabled = ?,
			is_validated = ?,
			updated_at = NOW()
		WHERE id = ?`

	_, err := r.db.ExecContext(ctx, query,
		rule.Name,
		rule.Description,
		rule.PatternRegex,
		rule.PatternFlags,
		rule.Confidence,
		rule.Priority,
		rule.MaskPattern,
		rule.MaskChar,
		rule.MaskStart,
		rule.MaskEnd,
		rule.IsEnabled,
		rule.IsValidated,
		rule.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update custom rule: %w", err)
	}

	return nil
}

func (r *Repository) DeleteCustomRule(ctx context.Context, tenantID uint64, ruleCode string) error {
	query := `DELETE FROM custom_rules WHERE tenant_id = ? AND rule_code = ?`

	_, err := r.db.ExecContext(ctx, query, tenantID, ruleCode)
	if err != nil {
		return fmt.Errorf("failed to delete custom rule: %w", err)
	}

	return nil
}

func (r *Repository) CountCustomRules(ctx context.Context, tenantID uint64) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM custom_rules WHERE tenant_id = ?`

	if err := r.db.GetContext(ctx, &count, query, tenantID); err != nil {
		return 0, fmt.Errorf("failed to count custom rules: %w", err)
	}

	return count, nil
}
