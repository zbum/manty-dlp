package models

import (
	"database/sql"
	"time"
)

type AdminRole string

const (
	AdminRoleSuper  AdminRole = "super_admin"
	AdminRoleTenant AdminRole = "tenant_admin"
)

type AdminStatus string

const (
	AdminStatusActive   AdminStatus = "active"
	AdminStatusInactive AdminStatus = "inactive"
)

type Admin struct {
	ID           uint64         `db:"id" json:"id"`
	Email        string         `db:"email" json:"email"`
	PasswordHash string         `db:"password_hash" json:"-"`
	Name         string         `db:"name" json:"name"`
	Role         AdminRole      `db:"role" json:"role"`
	TenantID     sql.NullInt64  `db:"tenant_id" json:"-"`
	Status       AdminStatus    `db:"status" json:"status"`
	LastLoginAt  sql.NullTime   `db:"last_login_at" json:"last_login_at,omitempty"`
	CreatedAt    time.Time      `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time      `db:"updated_at" json:"updated_at"`
}

// GetTenantID returns tenant ID as pointer (nil for super_admin)
func (a *Admin) GetTenantID() *uint64 {
	if a.TenantID.Valid {
		id := uint64(a.TenantID.Int64)
		return &id
	}
	return nil
}

// IsSuperAdmin checks if admin is super admin
func (a *Admin) IsSuperAdmin() bool {
	return a.Role == AdminRoleSuper
}

// CanAccessTenant checks if admin can access the given tenant
func (a *Admin) CanAccessTenant(tenantID uint64) bool {
	if a.IsSuperAdmin() {
		return true
	}
	return a.TenantID.Valid && uint64(a.TenantID.Int64) == tenantID
}

// AdminResponse is the response DTO for admin
type AdminResponse struct {
	ID          uint64      `json:"id"`
	Email       string      `json:"email"`
	Name        string      `json:"name"`
	Role        AdminRole   `json:"role"`
	TenantID    *uint64     `json:"tenant_id,omitempty"`
	TenantName  string      `json:"tenant_name,omitempty"`
	Status      AdminStatus `json:"status"`
	LastLoginAt *time.Time  `json:"last_login_at,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
}

// ToResponse converts Admin to AdminResponse
func (a *Admin) ToResponse() *AdminResponse {
	resp := &AdminResponse{
		ID:        a.ID,
		Email:     a.Email,
		Name:      a.Name,
		Role:      a.Role,
		TenantID:  a.GetTenantID(),
		Status:    a.Status,
		CreatedAt: a.CreatedAt,
	}
	if a.LastLoginAt.Valid {
		resp.LastLoginAt = &a.LastLoginAt.Time
	}
	return resp
}

// CreateAdminRequest is the request DTO for creating admin
type CreateAdminRequest struct {
	Email    string    `json:"email" binding:"required,email"`
	Password string    `json:"password" binding:"required,min=6"`
	Name     string    `json:"name" binding:"required"`
	Role     AdminRole `json:"role" binding:"required"`
	TenantID *uint64   `json:"tenant_id"`
}

// UpdateAdminRequest is the request DTO for updating admin
type UpdateAdminRequest struct {
	Email    string      `json:"email"`
	Password string      `json:"password"`
	Name     string      `json:"name"`
	Role     AdminRole   `json:"role"`
	TenantID *uint64     `json:"tenant_id"`
	Status   AdminStatus `json:"status"`
}

// Session represents an admin session
type Session struct {
	ID        string
	AdminID   uint64
	Email     string
	Name      string
	Role      AdminRole
	TenantID  *uint64
	ExpiresAt time.Time
}

// IsExpired checks if session is expired
func (s *Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

// IsSuperAdmin checks if session is for super admin
func (s *Session) IsSuperAdmin() bool {
	return s.Role == AdminRoleSuper
}

// CanAccessTenant checks if session can access the given tenant
func (s *Session) CanAccessTenant(tenantID uint64) bool {
	if s.IsSuperAdmin() {
		return true
	}
	return s.TenantID != nil && *s.TenantID == tenantID
}
