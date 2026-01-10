package detectionlog

import (
	"context"

	"manty-dlp/models"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Create creates a new detection log entry
func (s *Service) Create(ctx context.Context, req *models.CreateDetectionLogRequest) (*models.DetectionLog, error) {
	return s.repo.Create(ctx, req)
}

// GetByID retrieves a detection log by ID
func (s *Service) GetByID(ctx context.Context, id uint64) (*models.DetectionLog, error) {
	return s.repo.GetByID(ctx, id)
}

// List returns paginated detection logs
func (s *Service) List(ctx context.Context, tenantID *uint64, page, limit int, scanType string) (*models.DetectionLogListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	logs, total, err := s.repo.List(ctx, tenantID, page, limit, scanType)
	if err != nil {
		return nil, err
	}

	responses := make([]*models.DetectionLogResponse, len(logs))
	for i, log := range logs {
		responses[i] = log.ToResponse(false)
	}

	return &models.DetectionLogListResponse{
		Logs: responses,
		Pagination: &models.Pagination{
			Page:  page,
			Limit: limit,
			Total: total,
		},
	}, nil
}

// GetStats returns scan statistics for a tenant
func (s *Service) GetStats(ctx context.Context, tenantID uint64) (totalScans int64, totalFindings int64, err error) {
	return s.repo.GetStatsByTenant(ctx, tenantID)
}

// CountByTenant returns count of logs for a tenant
func (s *Service) CountByTenant(ctx context.Context, tenantID uint64) (int64, error) {
	return s.repo.CountByTenant(ctx, tenantID)
}

// DeleteOldLogs removes logs older than specified days
func (s *Service) DeleteOldLogs(ctx context.Context, tenantID uint64, days int) (int64, error) {
	return s.repo.DeleteOlderThan(ctx, tenantID, days)
}
