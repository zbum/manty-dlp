package tenant

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"

	"github.com/google/uuid"

	"manty-dlp/models"
	"manty-dlp/pkg/cache"
)

type Service struct {
	repo  *Repository
	cache *cache.RedisCache
}

func NewService(repo *Repository, cache *cache.RedisCache) *Service {
	return &Service{
		repo:  repo,
		cache: cache,
	}
}

func (s *Service) Create(ctx context.Context, req *models.CreateTenantRequest) (*models.Tenant, error) {
	apiKey := generateAPIKey()
	apiKeyHash := hashAPIKey(apiKey)

	plan := req.Plan
	if plan == "" {
		plan = models.TenantPlanStandard
	}

	dailyLimit := req.DailyScanLimit
	if dailyLimit == 0 {
		dailyLimit = 10000
	}

	tenant := &models.Tenant{
		UUID:             uuid.New().String(),
		Name:             req.Name,
		APIKey:           apiKey,
		APIKeyHash:       apiKeyHash,
		Status:           models.TenantStatusActive,
		Plan:             plan,
		DailyScanLimit:   dailyLimit,
		MonthlyScanLimit: dailyLimit * 30,
		MaxCustomRules:   50,
	}

	if req.ContactEmail != "" {
		tenant.ContactEmail = sql.NullString{String: req.ContactEmail, Valid: true}
	}

	if err := s.repo.Create(ctx, tenant); err != nil {
		return nil, err
	}

	if err := s.repo.InitDefaultRuleSettings(ctx, tenant.ID); err != nil {
		return nil, err
	}

	return tenant, nil
}

func (s *Service) GetByID(ctx context.Context, id uint64) (*models.Tenant, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) GetByUUID(ctx context.Context, uuid string) (*models.Tenant, error) {
	return s.repo.GetByUUID(ctx, uuid)
}

func (s *Service) GetByAPIKey(ctx context.Context, apiKey string) (*models.Tenant, error) {
	cacheKey := fmt.Sprintf("apikey:%s", hashAPIKey(apiKey))

	if s.cache != nil {
		var tenant models.Tenant
		if err := s.cache.Get(ctx, cacheKey, &tenant); err == nil {
			return &tenant, nil
		}
	}

	tenant, err := s.repo.GetByAPIKey(ctx, apiKey)
	if err != nil {
		return nil, err
	}

	if tenant != nil && s.cache != nil {
		_ = s.cache.Set(ctx, cacheKey, tenant, 5*60*1000*1000*1000) // 5 minutes in nanoseconds
	}

	return tenant, nil
}

func (s *Service) List(ctx context.Context, page, limit int, status, search string) (*models.TenantListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	tenants, total, err := s.repo.List(ctx, page, limit, status, search)
	if err != nil {
		return nil, err
	}

	responses := make([]*models.TenantResponse, len(tenants))
	for i, t := range tenants {
		responses[i] = t.ToResponse(false)
	}

	return &models.TenantListResponse{
		Tenants: responses,
		Pagination: &models.Pagination{
			Page:  page,
			Limit: limit,
			Total: total,
		},
	}, nil
}

func (s *Service) Update(ctx context.Context, uuid string, req *models.UpdateTenantRequest) (*models.Tenant, error) {
	tenant, err := s.repo.GetByUUID(ctx, uuid)
	if err != nil {
		return nil, err
	}
	if tenant == nil {
		return nil, fmt.Errorf("tenant not found")
	}

	if req.Name != "" {
		tenant.Name = req.Name
	}
	if req.Status != "" {
		tenant.Status = req.Status
	}
	if req.Plan != "" {
		tenant.Plan = req.Plan
	}
	if req.DailyScanLimit > 0 {
		tenant.DailyScanLimit = req.DailyScanLimit
	}
	if req.MonthlyScanLimit > 0 {
		tenant.MonthlyScanLimit = req.MonthlyScanLimit
	}
	if req.MaxCustomRules > 0 {
		tenant.MaxCustomRules = req.MaxCustomRules
	}
	if req.ContactEmail != "" {
		tenant.ContactEmail = sql.NullString{String: req.ContactEmail, Valid: true}
	}
	if req.WebhookURL != "" {
		tenant.WebhookURL = sql.NullString{String: req.WebhookURL, Valid: true}
	}

	if err := s.repo.Update(ctx, tenant); err != nil {
		return nil, err
	}

	s.invalidateCache(ctx, tenant)

	return tenant, nil
}

func (s *Service) Delete(ctx context.Context, uuid string) error {
	tenant, err := s.repo.GetByUUID(ctx, uuid)
	if err != nil {
		return err
	}
	if tenant == nil {
		return fmt.Errorf("tenant not found")
	}

	if err := s.repo.SoftDelete(ctx, tenant.ID); err != nil {
		return err
	}

	s.invalidateCache(ctx, tenant)

	return nil
}

func (s *Service) RegenerateAPIKey(ctx context.Context, uuid string) (string, error) {
	tenant, err := s.repo.GetByUUID(ctx, uuid)
	if err != nil {
		return "", err
	}
	if tenant == nil {
		return "", fmt.Errorf("tenant not found")
	}

	newAPIKey := generateAPIKey()
	newAPIKeyHash := hashAPIKey(newAPIKey)

	if err := s.repo.UpdateAPIKey(ctx, tenant.ID, newAPIKey, newAPIKeyHash); err != nil {
		return "", err
	}

	s.invalidateCache(ctx, tenant)

	return newAPIKey, nil
}

func (s *Service) invalidateCache(ctx context.Context, tenant *models.Tenant) {
	if s.cache == nil {
		return
	}

	cacheKey := fmt.Sprintf("apikey:%s", tenant.APIKeyHash)
	_ = s.cache.Delete(ctx, cacheKey)
}

func generateAPIKey() string {
	bytes := make([]byte, 32)
	_, _ = rand.Read(bytes)
	return "mdk_" + hex.EncodeToString(bytes)
}

func hashAPIKey(apiKey string) string {
	hash := sha256.Sum256([]byte(apiKey))
	return hex.EncodeToString(hash[:])
}
