package detector

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"manty-dlp/config"
	"manty-dlp/internal/rule"
	"manty-dlp/models"
	"manty-dlp/pkg/cache"
)

type TenantDetector struct {
	tenantID           uint64
	enabledSystemRules map[string]bool
	customRules        []*models.CustomRule
	customMatchers     []*regexp.Regexp
	baseDetector       *Detector
	createdAt          time.Time
}

func NewTenantDetector(tenantID uint64, enabledSystemRules map[string]bool, customRules []*models.CustomRule, baseDetector *Detector) *TenantDetector {
	td := &TenantDetector{
		tenantID:           tenantID,
		enabledSystemRules: enabledSystemRules,
		customRules:        customRules,
		baseDetector:       baseDetector,
		createdAt:          time.Now(),
	}

	td.customMatchers = make([]*regexp.Regexp, 0, len(customRules))
	for _, rule := range customRules {
		if re, err := regexp.Compile(rule.PatternRegex); err == nil {
			td.customMatchers = append(td.customMatchers, re)
		}
	}

	return td
}

func (d *TenantDetector) Scan(text string) *models.ScanResult {
	var allResults []models.DetectionResult

	baseResult := d.baseDetector.Scan(text)
	for _, r := range baseResult.Results {
		ruleCode := string(r.Type)
		if enabled, ok := d.enabledSystemRules[ruleCode]; ok && enabled {
			allResults = append(allResults, r)
		}
	}

	for i, matcher := range d.customMatchers {
		if i >= len(d.customRules) {
			break
		}
		customRule := d.customRules[i]
		if !customRule.IsEnabled {
			continue
		}

		matches := matcher.FindAllStringIndex(text, -1)
		for _, match := range matches {
			value := text[match[0]:match[1]]
			allResults = append(allResults, models.DetectionResult{
				Type:       models.PIIType("CUSTOM_" + customRule.RuleCode),
				Value:      value,
				Masked:     applyCustomMask(value, customRule),
				Position:   models.Position{Start: match[0], End: match[1]},
				Confidence: customRule.Confidence,
			})
		}
	}

	uniqueResults := removeDuplicates(allResults)

	sort.Slice(uniqueResults, func(i, j int) bool {
		return uniqueResults[i].Position.Start < uniqueResults[j].Position.Start
	})

	return &models.ScanResult{
		Found:   len(uniqueResults) > 0,
		Count:   len(uniqueResults),
		Results: uniqueResults,
	}
}

func (d *TenantDetector) ScanWithOptions(text string, options *models.ScanOptions) *models.ScanResult {
	result := d.Scan(text)

	if options == nil {
		return result
	}

	if options.IncludeContext {
		contextLen := options.ContextLength
		if contextLen == 0 {
			contextLen = 50
		}
		for i := range result.Results {
			result.Results[i].Context = extractContext(text, result.Results[i].Position, contextLen)
		}
	}

	return result
}

func applyCustomMask(value string, rule *models.CustomRule) string {
	if rule.MaskPattern != "" && rule.MaskPattern != "****" {
		return rule.MaskPattern
	}

	maskChar := '*'
	if rule.MaskChar != "" {
		maskChar = rune(rule.MaskChar[0])
	}

	start := rule.MaskStart
	end := rule.MaskEnd

	if start < 0 {
		start = 0
	}
	if end < 0 || end > len(value) {
		end = len(value)
	}
	if start >= len(value) {
		return strings.Repeat(string(maskChar), len(value))
	}
	if end <= start {
		return strings.Repeat(string(maskChar), len(value))
	}

	prefix := value[:start]
	suffix := ""
	if end < len(value) {
		suffix = value[end:]
	}
	masked := strings.Repeat(string(maskChar), end-start)

	return prefix + masked + suffix
}

type TenantDetectorFactory struct {
	baseDetector *Detector
	ruleService  *rule.Service
	memCache     *cache.MemoryCache
	mu           sync.RWMutex
}

func NewTenantDetectorFactory(cfg *config.DetectorConfig, ruleService *rule.Service) *TenantDetectorFactory {
	return &TenantDetectorFactory{
		baseDetector: NewDetector(cfg),
		ruleService:  ruleService,
		memCache:     cache.NewMemoryCache(15*time.Minute, 5*time.Minute),
	}
}

func (f *TenantDetectorFactory) GetDetector(ctx context.Context, tenantID uint64) (*TenantDetector, error) {
	cacheKey := tenantDetectorCacheKey(tenantID)

	if cached, found := f.memCache.GetTyped(cacheKey); found {
		if td, ok := cached.(*TenantDetector); ok {
			return td, nil
		}
	}

	enabledRules, customRules, err := f.ruleService.GetEnabledRulesForTenant(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	td := NewTenantDetector(tenantID, enabledRules, customRules, f.baseDetector)

	f.memCache.SetDefault(cacheKey, td)

	return td, nil
}

func (f *TenantDetectorFactory) InvalidateDetector(tenantID uint64) {
	cacheKey := tenantDetectorCacheKey(tenantID)
	_ = f.memCache.Delete(context.Background(), cacheKey)
}

func (f *TenantDetectorFactory) GetBaseDetector() *Detector {
	return f.baseDetector
}

func tenantDetectorCacheKey(tenantID uint64) string {
	return fmt.Sprintf("detector:%d", tenantID)
}
