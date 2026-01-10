package models

import (
	"database/sql"
	"time"
)

type RuleCategory string

const (
	RuleCategoryKorean    RuleCategory = "korean"
	RuleCategoryGlobal    RuleCategory = "global"
	RuleCategoryFinancial RuleCategory = "financial"
)

type SystemRule struct {
	ID                uint64         `db:"id" json:"id"`
	RuleCode          string         `db:"rule_code" json:"rule_code"`
	Name              string         `db:"name" json:"name"`
	Description       sql.NullString `db:"description" json:"-"`
	Category          RuleCategory   `db:"category" json:"category"`
	PatternRegex      sql.NullString `db:"pattern_regex" json:"-"`
	HasValidator      bool           `db:"has_validator" json:"has_validator"`
	DefaultConfidence float64        `db:"default_confidence" json:"default_confidence"`
	IsActive          bool           `db:"is_active" json:"is_active"`
	DisplayOrder      int            `db:"display_order" json:"display_order"`
	CreatedAt         time.Time      `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time      `db:"updated_at" json:"updated_at"`
}

func (r *SystemRule) GetDescription() string {
	if r.Description.Valid {
		return r.Description.String
	}
	return ""
}

func (r *SystemRule) GetPatternRegex() string {
	if r.PatternRegex.Valid {
		return r.PatternRegex.String
	}
	return ""
}

type TenantRuleSetting struct {
	ID                  uint64          `db:"id" json:"id"`
	TenantID            uint64          `db:"tenant_id" json:"-"`
	SystemRuleID        uint64          `db:"system_rule_id" json:"-"`
	IsEnabled           bool            `db:"is_enabled" json:"is_enabled"`
	ConfidenceThreshold sql.NullFloat64 `db:"confidence_threshold" json:"-"`
	CreatedAt           time.Time       `db:"created_at" json:"created_at"`
	UpdatedAt           time.Time       `db:"updated_at" json:"updated_at"`
}

func (s *TenantRuleSetting) GetConfidenceThreshold() *float64 {
	if s.ConfidenceThreshold.Valid {
		return &s.ConfidenceThreshold.Float64
	}
	return nil
}

type CustomRule struct {
	ID           uint64    `db:"id" json:"id"`
	TenantID     uint64    `db:"tenant_id" json:"-"`
	RuleCode     string    `db:"rule_code" json:"rule_code"`
	Name         string    `db:"name" json:"name"`
	Description  string    `db:"description" json:"description"`
	PatternRegex string    `db:"pattern_regex" json:"pattern_regex"`
	PatternFlags string    `db:"pattern_flags" json:"pattern_flags,omitempty"`
	Confidence   float64   `db:"confidence" json:"confidence"`
	Priority     int       `db:"priority" json:"priority"`
	MaskPattern  string    `db:"mask_pattern" json:"mask_pattern"`
	MaskChar     string    `db:"mask_char" json:"mask_char"`
	MaskStart    int       `db:"mask_start" json:"mask_start"`
	MaskEnd      int       `db:"mask_end" json:"mask_end"`
	IsEnabled    bool      `db:"is_enabled" json:"is_enabled"`
	IsValidated  bool      `db:"is_validated" json:"is_validated"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

type SystemRuleWithSetting struct {
	ID                  uint64       `json:"id"`
	RuleCode            string       `json:"rule_code"`
	Name                string       `json:"name"`
	Description         string       `json:"description"`
	Category            RuleCategory `json:"category"`
	HasValidator        bool         `json:"has_validator"`
	DefaultConfidence   float64      `json:"default_confidence"`
	IsActive            bool         `json:"is_active"`
	DisplayOrder        int          `json:"display_order"`
	IsEnabled           bool         `json:"is_enabled"`
	ConfidenceThreshold *float64     `json:"confidence_threshold,omitempty"`
}

func NewSystemRuleWithSetting(rule *SystemRule, isEnabled bool, confidenceThreshold *float64) *SystemRuleWithSetting {
	return &SystemRuleWithSetting{
		ID:                  rule.ID,
		RuleCode:            rule.RuleCode,
		Name:                rule.Name,
		Description:         rule.GetDescription(),
		Category:            rule.Category,
		HasValidator:        rule.HasValidator,
		DefaultConfidence:   rule.DefaultConfidence,
		IsActive:            rule.IsActive,
		DisplayOrder:        rule.DisplayOrder,
		IsEnabled:           isEnabled,
		ConfidenceThreshold: confidenceThreshold,
	}
}

type UpdateSystemRuleSettingRequest struct {
	IsEnabled           *bool    `json:"is_enabled"`
	ConfidenceThreshold *float64 `json:"confidence_threshold"`
}

type BatchUpdateSystemRuleSettingRequest struct {
	Rules []struct {
		RuleCode            string   `json:"rule_code" binding:"required"`
		IsEnabled           *bool    `json:"is_enabled"`
		ConfidenceThreshold *float64 `json:"confidence_threshold"`
	} `json:"rules" binding:"required"`
}

type CreateCustomRuleRequest struct {
	RuleCode     string  `json:"rule_code" binding:"required"`
	Name         string  `json:"name" binding:"required"`
	Description  string  `json:"description"`
	PatternRegex string  `json:"pattern_regex" binding:"required"`
	PatternFlags string  `json:"pattern_flags"`
	Confidence   float64 `json:"confidence"`
	Priority     int     `json:"priority"`
	MaskPattern  string  `json:"mask_pattern"`
	MaskChar     string  `json:"mask_char"`
	MaskStart    int     `json:"mask_start"`
	MaskEnd      int     `json:"mask_end"`
}

type UpdateCustomRuleRequest struct {
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	PatternRegex string  `json:"pattern_regex"`
	PatternFlags string  `json:"pattern_flags"`
	Confidence   float64 `json:"confidence"`
	Priority     int     `json:"priority"`
	MaskPattern  string  `json:"mask_pattern"`
	MaskChar     string  `json:"mask_char"`
	MaskStart    int     `json:"mask_start"`
	MaskEnd      int     `json:"mask_end"`
	IsEnabled    *bool   `json:"is_enabled"`
}

type TestCustomRuleRequest struct {
	PatternRegex string `json:"pattern_regex" binding:"required"`
	TestText     string `json:"test_text" binding:"required"`
}

type TestCustomRuleResponse struct {
	IsValid       bool             `json:"is_valid"`
	Matches       []TestRuleMatch  `json:"matches"`
	ExecutionTime int64            `json:"execution_time_ms"`
	Error         string           `json:"error,omitempty"`
}

type TestRuleMatch struct {
	Value    string   `json:"value"`
	Position Position `json:"position"`
}
