package rule

import (
	"context"
	"fmt"
	"regexp"
	"time"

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

func (s *Service) GetSystemRules(ctx context.Context) ([]*models.SystemRule, error) {
	return s.repo.GetAllSystemRules(ctx)
}

func (s *Service) SetSystemRuleSetting(ctx context.Context, tenantID uint64, ruleCode string, isEnabled bool, confidence *float64) error {
	rule, err := s.repo.GetSystemRuleByCode(ctx, ruleCode)
	if err != nil {
		return err
	}
	if rule == nil {
		return fmt.Errorf("system rule not found: %s", ruleCode)
	}
	if err := s.repo.UpsertTenantRuleSetting(ctx, tenantID, rule.ID, isEnabled, confidence); err != nil {
		return err
	}
	s.invalidateTenantRulesCache(ctx, tenantID)
	return nil
}

func (s *Service) GetSystemRulesWithSettings(ctx context.Context, tenantID uint64) ([]*models.SystemRuleWithSetting, error) {
	rules, err := s.repo.GetAllSystemRules(ctx)
	if err != nil {
		return nil, err
	}

	settings, err := s.repo.GetTenantRuleSettings(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	settingMap := make(map[uint64]*models.TenantRuleSetting)
	for _, setting := range settings {
		settingMap[setting.SystemRuleID] = setting
	}

	result := make([]*models.SystemRuleWithSetting, len(rules))
	for i, rule := range rules {
		isEnabled := true
		var confidenceThreshold *float64

		if setting, ok := settingMap[rule.ID]; ok {
			isEnabled = setting.IsEnabled
			confidenceThreshold = setting.GetConfidenceThreshold()
		}

		result[i] = models.NewSystemRuleWithSetting(rule, isEnabled, confidenceThreshold)
	}

	return result, nil
}

func (s *Service) UpdateSystemRuleSetting(ctx context.Context, tenantID uint64, ruleCode string, req *models.UpdateSystemRuleSettingRequest) error {
	rule, err := s.repo.GetSystemRuleByCode(ctx, ruleCode)
	if err != nil {
		return err
	}
	if rule == nil {
		return fmt.Errorf("system rule not found: %s", ruleCode)
	}

	isEnabled := true
	if req.IsEnabled != nil {
		isEnabled = *req.IsEnabled
	} else {
		existingSetting, err := s.repo.GetTenantRuleSetting(ctx, tenantID, rule.ID)
		if err != nil {
			return err
		}
		if existingSetting != nil {
			isEnabled = existingSetting.IsEnabled
		}
	}

	if err := s.repo.UpsertTenantRuleSetting(ctx, tenantID, rule.ID, isEnabled, req.ConfidenceThreshold); err != nil {
		return err
	}

	s.invalidateTenantRulesCache(ctx, tenantID)

	return nil
}

func (s *Service) BatchUpdateSystemRuleSettings(ctx context.Context, tenantID uint64, req *models.BatchUpdateSystemRuleSettingRequest) error {
	for _, ruleReq := range req.Rules {
		rule, err := s.repo.GetSystemRuleByCode(ctx, ruleReq.RuleCode)
		if err != nil {
			return err
		}
		if rule == nil {
			return fmt.Errorf("system rule not found: %s", ruleReq.RuleCode)
		}

		isEnabled := true
		if ruleReq.IsEnabled != nil {
			isEnabled = *ruleReq.IsEnabled
		}

		if err := s.repo.UpsertTenantRuleSetting(ctx, tenantID, rule.ID, isEnabled, ruleReq.ConfidenceThreshold); err != nil {
			return err
		}
	}

	s.invalidateTenantRulesCache(ctx, tenantID)

	return nil
}

func (s *Service) GetCustomRules(ctx context.Context, tenantID uint64) ([]*models.CustomRule, error) {
	return s.repo.GetCustomRules(ctx, tenantID)
}

func (s *Service) CreateCustomRule(ctx context.Context, tenantID uint64, maxCustomRules int, req *models.CreateCustomRuleRequest) (*models.CustomRule, error) {
	count, err := s.repo.CountCustomRules(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if count >= maxCustomRules {
		return nil, fmt.Errorf("max custom rules limit reached: %d", maxCustomRules)
	}

	existing, err := s.repo.GetCustomRuleByCode(ctx, tenantID, req.RuleCode)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, fmt.Errorf("rule code already exists: %s", req.RuleCode)
	}

	_, isValid, validationErr := validateRegex(req.PatternRegex)
	if !isValid {
		return nil, fmt.Errorf("invalid regex pattern: %s", validationErr)
	}

	confidence := req.Confidence
	if confidence == 0 {
		confidence = 0.80
	}

	priority := req.Priority
	if priority == 0 {
		priority = 100
	}

	maskPattern := req.MaskPattern
	if maskPattern == "" {
		maskPattern = "****"
	}

	maskChar := req.MaskChar
	if maskChar == "" {
		maskChar = "*"
	}

	rule := &models.CustomRule{
		TenantID:     tenantID,
		RuleCode:     req.RuleCode,
		Name:         req.Name,
		Description:  req.Description,
		PatternRegex: req.PatternRegex,
		PatternFlags: req.PatternFlags,
		Confidence:   confidence,
		Priority:     priority,
		MaskPattern:  maskPattern,
		MaskChar:     maskChar,
		MaskStart:    req.MaskStart,
		MaskEnd:      req.MaskEnd,
		IsEnabled:    true,
		IsValidated:  true,
	}

	if err := s.repo.CreateCustomRule(ctx, rule); err != nil {
		return nil, err
	}

	s.invalidateTenantRulesCache(ctx, tenantID)

	return rule, nil
}

func (s *Service) UpdateCustomRule(ctx context.Context, tenantID uint64, ruleCode string, req *models.UpdateCustomRuleRequest) (*models.CustomRule, error) {
	rule, err := s.repo.GetCustomRuleByCode(ctx, tenantID, ruleCode)
	if err != nil {
		return nil, err
	}
	if rule == nil {
		return nil, fmt.Errorf("custom rule not found: %s", ruleCode)
	}

	if req.Name != "" {
		rule.Name = req.Name
	}
	if req.Description != "" {
		rule.Description = req.Description
	}
	if req.PatternRegex != "" {
		_, isValid, validationErr := validateRegex(req.PatternRegex)
		if !isValid {
			return nil, fmt.Errorf("invalid regex pattern: %s", validationErr)
		}
		rule.PatternRegex = req.PatternRegex
		rule.IsValidated = true
	}
	if req.PatternFlags != "" {
		rule.PatternFlags = req.PatternFlags
	}
	if req.Confidence > 0 {
		rule.Confidence = req.Confidence
	}
	if req.Priority > 0 {
		rule.Priority = req.Priority
	}
	if req.MaskPattern != "" {
		rule.MaskPattern = req.MaskPattern
	}
	if req.MaskChar != "" {
		rule.MaskChar = req.MaskChar
	}
	if req.MaskStart != 0 {
		rule.MaskStart = req.MaskStart
	}
	if req.MaskEnd != 0 {
		rule.MaskEnd = req.MaskEnd
	}
	if req.IsEnabled != nil {
		rule.IsEnabled = *req.IsEnabled
	}

	if err := s.repo.UpdateCustomRule(ctx, rule); err != nil {
		return nil, err
	}

	s.invalidateTenantRulesCache(ctx, tenantID)

	return rule, nil
}

func (s *Service) DeleteCustomRule(ctx context.Context, tenantID uint64, ruleCode string) error {
	rule, err := s.repo.GetCustomRuleByCode(ctx, tenantID, ruleCode)
	if err != nil {
		return err
	}
	if rule == nil {
		return fmt.Errorf("custom rule not found: %s", ruleCode)
	}

	if err := s.repo.DeleteCustomRule(ctx, tenantID, ruleCode); err != nil {
		return err
	}

	s.invalidateTenantRulesCache(ctx, tenantID)

	return nil
}

func (s *Service) TestCustomRule(ctx context.Context, req *models.TestCustomRuleRequest) *models.TestCustomRuleResponse {
	start := time.Now()

	re, isValid, validationErr := validateRegex(req.PatternRegex)
	if !isValid {
		return &models.TestCustomRuleResponse{
			IsValid:       false,
			Matches:       []models.TestRuleMatch{},
			ExecutionTime: time.Since(start).Milliseconds(),
			Error:         validationErr,
		}
	}

	matches := re.FindAllStringIndex(req.TestText, -1)
	result := &models.TestCustomRuleResponse{
		IsValid:       true,
		Matches:       make([]models.TestRuleMatch, len(matches)),
		ExecutionTime: time.Since(start).Milliseconds(),
	}

	for i, match := range matches {
		result.Matches[i] = models.TestRuleMatch{
			Value: req.TestText[match[0]:match[1]],
			Position: models.Position{
				Start: match[0],
				End:   match[1],
			},
		}
	}

	return result
}

func (s *Service) GetEnabledRulesForTenant(ctx context.Context, tenantID uint64) (enabledSystemRules map[string]bool, customRules []*models.CustomRule, err error) {
	cacheKey := fmt.Sprintf("tenant:rules:%d", tenantID)

	type cachedRules struct {
		EnabledSystemRules map[string]bool    `json:"enabled_system_rules"`
		CustomRules        []*models.CustomRule `json:"custom_rules"`
	}

	if s.cache != nil {
		var cached cachedRules
		if err := s.cache.Get(ctx, cacheKey, &cached); err == nil {
			return cached.EnabledSystemRules, cached.CustomRules, nil
		}
	}

	rulesWithSettings, err := s.GetSystemRulesWithSettings(ctx, tenantID)
	if err != nil {
		return nil, nil, err
	}

	enabledSystemRules = make(map[string]bool)
	for _, rule := range rulesWithSettings {
		enabledSystemRules[rule.RuleCode] = rule.IsEnabled
	}

	customRules, err = s.repo.GetEnabledCustomRules(ctx, tenantID)
	if err != nil {
		return nil, nil, err
	}

	if s.cache != nil {
		cached := cachedRules{
			EnabledSystemRules: enabledSystemRules,
			CustomRules:        customRules,
		}
		_ = s.cache.Set(ctx, cacheKey, cached, 10*time.Minute)
	}

	return enabledSystemRules, customRules, nil
}

func (s *Service) invalidateTenantRulesCache(ctx context.Context, tenantID uint64) {
	if s.cache == nil {
		return
	}
	cacheKey := fmt.Sprintf("tenant:rules:%d", tenantID)
	_ = s.cache.Delete(ctx, cacheKey)
}

func validateRegex(pattern string) (*regexp.Regexp, bool, string) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, false, err.Error()
	}
	return re, true, ""
}
