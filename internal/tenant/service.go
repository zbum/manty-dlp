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
	// Check if name already exists
	existing, err := s.repo.GetByName(ctx, req.Name)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, fmt.Errorf("tenant name already exists")
	}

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

	if req.Name != "" && req.Name != tenant.Name {
		// Check if new name already exists
		existing, err := s.repo.GetByName(ctx, req.Name)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return nil, fmt.Errorf("tenant name already exists")
		}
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

// Count returns total number of active tenants
func (s *Service) Count(ctx context.Context) (int64, error) {
	return s.repo.Count(ctx)
}

// CountByStatus returns count of tenants by status
func (s *Service) CountByStatus(ctx context.Context, status string) (int64, error) {
	return s.repo.CountByStatus(ctx, status)
}

// ListSimple returns tenants with simple pagination (for web UI)
func (s *Service) ListSimple(ctx context.Context, limit, offset int) ([]*models.Tenant, error) {
	tenants, _, err := s.repo.List(ctx, 1, limit, "", "")
	if err != nil {
		return nil, err
	}
	return tenants, nil
}

// CreateSimple creates a tenant with minimal params (for web UI)
func (s *Service) CreateSimple(ctx context.Context, name, plan string) (*models.Tenant, error) {
	planType := models.TenantPlan(plan)
	if plan == "" {
		planType = models.TenantPlanStandard
	}
	return s.Create(ctx, &models.CreateTenantRequest{
		Name: name,
		Plan: planType,
	})
}

// UpdateDirect updates a tenant directly (for web UI)
func (s *Service) UpdateDirect(ctx context.Context, tenant *models.Tenant) error {
	// Check if name is being changed and if new name already exists
	original, err := s.repo.GetByID(ctx, tenant.ID)
	if err != nil {
		return err
	}
	if original != nil && tenant.Name != original.Name {
		existing, err := s.repo.GetByName(ctx, tenant.Name)
		if err != nil {
			return err
		}
		if existing != nil {
			return fmt.Errorf("tenant name already exists")
		}
	}

	if err := s.repo.Update(ctx, tenant); err != nil {
		return err
	}
	s.invalidateCache(ctx, tenant)
	return nil
}
