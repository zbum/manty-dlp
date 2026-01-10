package detectionlog

import (
	"context"
	"database/sql"
	"encoding/json"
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

func (r *Repository) Create(ctx context.Context, req *models.CreateDetectionLogRequest) (*models.DetectionLog, error) {
	summaryJSON, err := json.Marshal(req.FindingsSummary)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal findings summary: %w", err)
	}

	detailJSON, err := json.Marshal(req.FindingsDetail)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal findings detail: %w", err)
	}

	query := `
		INSERT INTO detection_logs (
			tenant_id, scan_type, file_name, file_type, file_size,
			total_findings, findings_summary, findings_detail,
			client_ip, request_id, processing_time_ms
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	var fileName, fileType, clientIP, requestID sql.NullString
	var fileSize, processingTimeMs sql.NullInt64

	if req.FileName != "" {
		fileName = sql.NullString{String: req.FileName, Valid: true}
	}
	if req.FileType != "" {
		fileType = sql.NullString{String: req.FileType, Valid: true}
	}
	if req.FileSize > 0 {
		fileSize = sql.NullInt64{Int64: req.FileSize, Valid: true}
	}
	if req.ClientIP != "" {
		clientIP = sql.NullString{String: req.ClientIP, Valid: true}
	}
	if req.RequestID != "" {
		requestID = sql.NullString{String: req.RequestID, Valid: true}
	}
	if req.ProcessingTimeMs > 0 {
		processingTimeMs = sql.NullInt64{Int64: req.ProcessingTimeMs, Valid: true}
	}

	result, err := r.db.ExecContext(ctx, query,
		req.TenantID,
		req.ScanType,
		fileName,
		fileType,
		fileSize,
		req.TotalFindings,
		summaryJSON,
		detailJSON,
		clientIP,
		requestID,
		processingTimeMs,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create detection log: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return &models.DetectionLog{
		ID:               uint64(id),
		TenantID:         req.TenantID,
		ScanType:         req.ScanType,
		FileName:         fileName,
		FileType:         fileType,
		FileSize:         fileSize,
		TotalFindings:    req.TotalFindings,
		FindingsSummary:  summaryJSON,
		FindingsDetail:   detailJSON,
		ClientIP:         clientIP,
		RequestID:        requestID,
		ProcessingTimeMs: processingTimeMs,
	}, nil
}

func (r *Repository) GetByID(ctx context.Context, id uint64) (*models.DetectionLog, error) {
	var log models.DetectionLog
	query := `SELECT * FROM detection_logs WHERE id = ?`

	if err := r.db.GetContext(ctx, &log, query, id); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get detection log by id: %w", err)
	}

	return &log, nil
}

func (r *Repository) List(ctx context.Context, tenantID *uint64, page, limit int, scanType string) ([]*models.DetectionLog, int64, error) {
	var logs []*models.DetectionLog
	var total int64

	offset := (page - 1) * limit

	countQuery := `SELECT COUNT(*) FROM detection_logs WHERE 1=1`
	listQuery := `SELECT * FROM detection_logs WHERE 1=1`

	args := []interface{}{}

	if tenantID != nil {
		countQuery += ` AND tenant_id = ?`
		listQuery += ` AND tenant_id = ?`
		args = append(args, *tenantID)
	}

	if scanType != "" {
		countQuery += ` AND scan_type = ?`
		listQuery += ` AND scan_type = ?`
		args = append(args, scanType)
	}

	if err := r.db.GetContext(ctx, &total, countQuery, args...); err != nil {
		return nil, 0, fmt.Errorf("failed to count detection logs: %w", err)
	}

	listQuery += ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	listArgs := append(args, limit, offset)

	if err := r.db.SelectContext(ctx, &logs, listQuery, listArgs...); err != nil {
		return nil, 0, fmt.Errorf("failed to list detection logs: %w", err)
	}

	return logs, total, nil
}

func (r *Repository) CountByTenant(ctx context.Context, tenantID uint64) (int64, error) {
	var count int64
	query := `SELECT COUNT(*) FROM detection_logs WHERE tenant_id = ?`
	if err := r.db.GetContext(ctx, &count, query, tenantID); err != nil {
		return 0, fmt.Errorf("failed to count detection logs: %w", err)
	}
	return count, nil
}

func (r *Repository) GetStatsByTenant(ctx context.Context, tenantID uint64) (totalScans int64, totalFindings int64, err error) {
	query := `SELECT COUNT(*) as total_scans, COALESCE(SUM(total_findings), 0) as total_findings FROM detection_logs WHERE tenant_id = ?`

	var stats struct {
		TotalScans    int64 `db:"total_scans"`
		TotalFindings int64 `db:"total_findings"`
	}

	if err := r.db.GetContext(ctx, &stats, query, tenantID); err != nil {
		return 0, 0, fmt.Errorf("failed to get stats: %w", err)
	}

	return stats.TotalScans, stats.TotalFindings, nil
}

func (r *Repository) DeleteOlderThan(ctx context.Context, tenantID uint64, days int) (int64, error) {
	query := `DELETE FROM detection_logs WHERE tenant_id = ? AND created_at < DATE_SUB(NOW(), INTERVAL ? DAY)`

	result, err := r.db.ExecContext(ctx, query, tenantID, days)
	if err != nil {
		return 0, fmt.Errorf("failed to delete old logs: %w", err)
	}

	affected, _ := result.RowsAffected()
	return affected, nil
}
