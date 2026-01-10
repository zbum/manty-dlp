package models

import (
	"database/sql"
	"time"
)

type TenantStatus string
type TenantPlan string

const (
	TenantStatusActive    TenantStatus = "active"
	TenantStatusSuspended TenantStatus = "suspended"
	TenantStatusDeleted   TenantStatus = "deleted"

	TenantPlanFree       TenantPlan = "free"
	TenantPlanStandard   TenantPlan = "standard"
	TenantPlanEnterprise TenantPlan = "enterprise"
)

type Tenant struct {
	ID                uint64         `db:"id" json:"-"`
	UUID              string         `db:"uuid" json:"uuid"`
	Name              string         `db:"name" json:"name"`
	APIKey            string         `db:"api_key" json:"-"`
	APIKeyHash        string         `db:"api_key_hash" json:"-"`
	Status            TenantStatus   `db:"status" json:"status"`
	Plan              TenantPlan     `db:"plan" json:"plan"`
	DailyScanLimit    int            `db:"daily_scan_limit" json:"daily_scan_limit"`
	MonthlyScanLimit  int            `db:"monthly_scan_limit" json:"monthly_scan_limit"`
	MaxCustomRules    int            `db:"max_custom_rules" json:"max_custom_rules"`
	ContactEmail      sql.NullString `db:"contact_email" json:"-"`
	WebhookURL        sql.NullString `db:"webhook_url" json:"-"`
	CreatedAt         time.Time      `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time      `db:"updated_at" json:"updated_at"`
	DeletedAt         sql.NullTime   `db:"deleted_at" json:"-"`
}

func (t *Tenant) GetContactEmail() string {
	if t.ContactEmail.Valid {
		return t.ContactEmail.String
	}
	return ""
}

func (t *Tenant) GetWebhookURL() string {
	if t.WebhookURL.Valid {
		return t.WebhookURL.String
	}
	return ""
}

type CreateTenantRequest struct {
	Name           string     `json:"name" binding:"required"`
	ContactEmail   string     `json:"contact_email"`
	Plan           TenantPlan `json:"plan"`
	DailyScanLimit int        `json:"daily_scan_limit"`
}

type UpdateTenantRequest struct {
	Name             string       `json:"name"`
	Status           TenantStatus `json:"status"`
	Plan             TenantPlan   `json:"plan"`
	DailyScanLimit   int          `json:"daily_scan_limit"`
	MonthlyScanLimit int          `json:"monthly_scan_limit"`
	MaxCustomRules   int          `json:"max_custom_rules"`
	ContactEmail     string       `json:"contact_email"`
	WebhookURL       string       `json:"webhook_url"`
}

type TenantResponse struct {
	UUID             string       `json:"uuid"`
	Name             string       `json:"name"`
	APIKey           string       `json:"api_key,omitempty"`
	Status           TenantStatus `json:"status"`
	Plan             TenantPlan   `json:"plan"`
	DailyScanLimit   int          `json:"daily_scan_limit"`
	MonthlyScanLimit int          `json:"monthly_scan_limit"`
	MaxCustomRules   int          `json:"max_custom_rules"`
	ContactEmail     string       `json:"contact_email,omitempty"`
	WebhookURL       string       `json:"webhook_url,omitempty"`
	CreatedAt        time.Time    `json:"created_at"`
}

func (t *Tenant) ToResponse(includeAPIKey bool) *TenantResponse {
	resp := &TenantResponse{
		UUID:             t.UUID,
		Name:             t.Name,
		Status:           t.Status,
		Plan:             t.Plan,
		DailyScanLimit:   t.DailyScanLimit,
		MonthlyScanLimit: t.MonthlyScanLimit,
		MaxCustomRules:   t.MaxCustomRules,
		ContactEmail:     t.GetContactEmail(),
		WebhookURL:       t.GetWebhookURL(),
		CreatedAt:        t.CreatedAt,
	}
	if includeAPIKey {
		resp.APIKey = t.APIKey
	}
	return resp
}

type TenantListResponse struct {
	Tenants    []*TenantResponse `json:"tenants"`
	Pagination *Pagination       `json:"pagination"`
}

type Pagination struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}
