package admin

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"fmt"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	"manty-dlp/models"
)

const (
	sessionDuration = 8 * time.Hour
	bcryptCost      = 10
)

type Service struct {
	repo     *Repository
	sessions map[string]*models.Session
	mu       sync.RWMutex
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo:     repo,
		sessions: make(map[string]*models.Session),
	}
}

// HashPassword hashes a password using bcrypt
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}
	return string(bytes), nil
}

// CheckPassword compares a password with its hash
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// Authenticate validates email and password, returns admin if valid
func (s *Service) Authenticate(ctx context.Context, email, password string) (*models.Admin, error) {
	admin, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if admin == nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	if admin.Status != models.AdminStatusActive {
		return nil, fmt.Errorf("account is inactive")
	}

	if !CheckPassword(password, admin.PasswordHash) {
		return nil, fmt.Errorf("invalid email or password")
	}

	// Update last login time
	_ = s.repo.UpdateLastLogin(ctx, admin.ID)

	return admin, nil
}

// CreateSession creates a new session for the admin
func (s *Service) CreateSession(admin *models.Admin) (*models.Session, error) {
	sessionID, err := generateSessionID()
	if err != nil {
		return nil, err
	}

	session := &models.Session{
		ID:        sessionID,
		AdminID:   admin.ID,
		Email:     admin.Email,
		Name:      admin.Name,
		Role:      admin.Role,
		TenantID:  admin.GetTenantID(),
		ExpiresAt: time.Now().Add(sessionDuration),
	}

	s.mu.Lock()
	s.sessions[sessionID] = session
	s.mu.Unlock()

	return session, nil
}

// GetSession retrieves a session by ID
func (s *Service) GetSession(sessionID string) *models.Session {
	s.mu.RLock()
	session, ok := s.sessions[sessionID]
	s.mu.RUnlock()

	if !ok {
		return nil
	}

	if session.IsExpired() {
		s.DeleteSession(sessionID)
		return nil
	}

	return session
}

// DeleteSession removes a session
func (s *Service) DeleteSession(sessionID string) {
	s.mu.Lock()
	delete(s.sessions, sessionID)
	s.mu.Unlock()
}

// Create creates a new admin
func (s *Service) Create(ctx context.Context, req *models.CreateAdminRequest) (*models.Admin, error) {
	// Check if email already exists
	existing, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, fmt.Errorf("email already exists")
	}

	// Validate role and tenant_id
	if req.Role == models.AdminRoleTenant && req.TenantID == nil {
		return nil, fmt.Errorf("tenant_id is required for tenant_admin role")
	}

	// Hash password
	passwordHash, err := HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	admin := &models.Admin{
		Email:        req.Email,
		PasswordHash: passwordHash,
		Name:         req.Name,
		Role:         req.Role,
		Status:       models.AdminStatusActive,
	}

	if req.TenantID != nil {
		admin.TenantID = sql.NullInt64{Int64: int64(*req.TenantID), Valid: true}
	}

	if err := s.repo.Create(ctx, admin); err != nil {
		return nil, err
	}

	return admin, nil
}

// GetByID gets an admin by ID
func (s *Service) GetByID(ctx context.Context, id uint64) (*models.Admin, error) {
	return s.repo.GetByID(ctx, id)
}

// GetByEmail gets an admin by email
func (s *Service) GetByEmail(ctx context.Context, email string) (*models.Admin, error) {
	return s.repo.GetByEmail(ctx, email)
}

// List lists all admins
func (s *Service) List(ctx context.Context, limit, offset int) ([]*models.Admin, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.repo.List(ctx, limit, offset)
}

// Update updates an admin
func (s *Service) Update(ctx context.Context, id uint64, req *models.UpdateAdminRequest) (*models.Admin, error) {
	admin, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if admin == nil {
		return nil, fmt.Errorf("admin not found")
	}

	// Check email uniqueness if changed
	if req.Email != "" && req.Email != admin.Email {
		existing, err := s.repo.GetByEmail(ctx, req.Email)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return nil, fmt.Errorf("email already exists")
		}
		admin.Email = req.Email
	}

	if req.Name != "" {
		admin.Name = req.Name
	}

	if req.Password != "" {
		passwordHash, err := HashPassword(req.Password)
		if err != nil {
			return nil, err
		}
		admin.PasswordHash = passwordHash
	}

	if req.Role != "" {
		admin.Role = req.Role
		if req.Role == models.AdminRoleTenant && req.TenantID == nil && !admin.TenantID.Valid {
			return nil, fmt.Errorf("tenant_id is required for tenant_admin role")
		}
	}

	if req.TenantID != nil {
		admin.TenantID = sql.NullInt64{Int64: int64(*req.TenantID), Valid: true}
	}

	if req.Status != "" {
		admin.Status = req.Status
	}

	if err := s.repo.Update(ctx, admin); err != nil {
		return nil, err
	}

	return admin, nil
}

// Delete deletes an admin
func (s *Service) Delete(ctx context.Context, id uint64) error {
	return s.repo.Delete(ctx, id)
}

// Count returns total count of admins
func (s *Service) Count(ctx context.Context) (int64, error) {
	return s.repo.Count(ctx)
}

// generateSessionID generates a cryptographically secure session ID
func generateSessionID() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate session id: %w", err)
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}
