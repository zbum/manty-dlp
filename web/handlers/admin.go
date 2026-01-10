package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"manty-dlp/internal/admin"
	"manty-dlp/internal/detectionlog"
	"manty-dlp/internal/rule"
	"manty-dlp/internal/tenant"
	"manty-dlp/models"
)

const sessionCookieName = "admin_session"

type AdminWebHandler struct {
	adminService  *admin.Service
	tenantService *tenant.Service
	ruleService   *rule.Service
	logService    *detectionlog.Service
}

func NewAdminWebHandler(as *admin.Service, ts *tenant.Service, rs *rule.Service, ls *detectionlog.Service) *AdminWebHandler {
	return &AdminWebHandler{
		adminService:  as,
		tenantService: ts,
		ruleService:   rs,
		logService:    ls,
	}
}

// getSession retrieves the current session from cookie
func (h *AdminWebHandler) getSession(c *gin.Context) *models.Session {
	sessionID, err := c.Cookie(sessionCookieName)
	if err != nil {
		return nil
	}
	return h.adminService.GetSession(sessionID)
}

// setSessionData sets common session data for templates
func (h *AdminWebHandler) setSessionData(c *gin.Context, data gin.H) gin.H {
	session := h.getSession(c)
	if session != nil {
		data["Session"] = session
		data["IsSuperAdmin"] = session.IsSuperAdmin()
	}
	return data
}

// AuthRequired middleware checks if user is authenticated
func (h *AdminWebHandler) AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := h.getSession(c)
		if session == nil {
			c.Redirect(http.StatusFound, "/admin/login")
			c.Abort()
			return
		}
		c.Set("session", session)
		c.Next()
	}
}

// SuperAdminRequired middleware checks if user is super admin
func (h *AdminWebHandler) SuperAdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := h.getSession(c)
		if session == nil || !session.IsSuperAdmin() {
			c.Redirect(http.StatusFound, "/admin")
			c.Abort()
			return
		}
		c.Next()
	}
}

// LoginPage shows the login page
func (h *AdminWebHandler) LoginPage(c *gin.Context) {
	if h.getSession(c) != nil {
		c.Redirect(http.StatusFound, "/admin")
		return
	}
	c.HTML(http.StatusOK, "admin/login.html", gin.H{})
}

// Login handles the login form submission
func (h *AdminWebHandler) Login(c *gin.Context) {
	email := c.PostForm("email")
	password := c.PostForm("password")

	admin, err := h.adminService.Authenticate(c.Request.Context(), email, password)
	if err != nil {
		c.HTML(http.StatusOK, "admin/login.html", gin.H{
			"Error": "Invalid email or password",
			"Email": email,
		})
		return
	}

	session, err := h.adminService.CreateSession(admin)
	if err != nil {
		c.HTML(http.StatusOK, "admin/login.html", gin.H{
			"Error": "Failed to create session",
			"Email": email,
		})
		return
	}

	c.SetCookie(sessionCookieName, session.ID, 3600*8, "/", "", false, true)
	c.Redirect(http.StatusFound, "/admin")
}

// Logout handles logout
func (h *AdminWebHandler) Logout(c *gin.Context) {
	sessionID, _ := c.Cookie(sessionCookieName)
	if sessionID != "" {
		h.adminService.DeleteSession(sessionID)
	}
	c.SetCookie(sessionCookieName, "", -1, "/", "", false, true)
	c.Redirect(http.StatusFound, "/admin/login")
}

// Dashboard shows the main dashboard
func (h *AdminWebHandler) Dashboard(c *gin.Context) {
	session := h.getSession(c)

	var tenants []*models.Tenant
	var totalTenants int64
	var activeTenants int64

	if session.IsSuperAdmin() {
		tenants, _ = h.tenantService.ListSimple(c.Request.Context(), 5, 0)
		totalTenants, _ = h.tenantService.Count(c.Request.Context())
		activeTenants, _ = h.tenantService.CountByStatus(c.Request.Context(), "active")
	} else if session.TenantID != nil {
		t, _ := h.tenantService.GetByID(c.Request.Context(), *session.TenantID)
		if t != nil {
			tenants = []*models.Tenant{t}
			totalTenants = 1
			if t.Status == models.TenantStatusActive {
				activeTenants = 1
			}
		}
	}

	systemRules, _ := h.ruleService.GetSystemRules(c.Request.Context())

	c.HTML(http.StatusOK, "admin/dashboard.html", h.setSessionData(c, gin.H{
		"ActiveMenu": "dashboard",
		"Stats": gin.H{
			"TotalTenants":  totalTenants,
			"ActiveTenants": activeTenants,
			"SystemRules":   len(systemRules),
		},
		"RecentTenants": tenants,
	}))
}

// TenantList shows the tenant list
func (h *AdminWebHandler) TenantList(c *gin.Context) {
	session := h.getSession(c)

	var tenants []*models.Tenant
	var totalTenants int64

	if session.IsSuperAdmin() {
		tenants, _ = h.tenantService.ListSimple(c.Request.Context(), 100, 0)
		totalTenants, _ = h.tenantService.Count(c.Request.Context())
	} else if session.TenantID != nil {
		t, _ := h.tenantService.GetByID(c.Request.Context(), *session.TenantID)
		if t != nil {
			tenants = []*models.Tenant{t}
			totalTenants = 1
		}
	}

	c.HTML(http.StatusOK, "admin/tenants.html", h.setSessionData(c, gin.H{
		"ActiveMenu":   "tenants",
		"Tenants":      tenants,
		"TotalTenants": totalTenants,
	}))
}

// TenantNewForm shows the new tenant form (super admin only)
func (h *AdminWebHandler) TenantNewForm(c *gin.Context) {
	c.HTML(http.StatusOK, "admin/tenant_new.html", h.setSessionData(c, gin.H{
		"ActiveMenu": "tenants",
	}))
}

// TenantCreate creates a new tenant (super admin only)
func (h *AdminWebHandler) TenantCreate(c *gin.Context) {
	name := c.PostForm("name")
	plan := c.PostForm("plan")

	if name == "" {
		c.HTML(http.StatusBadRequest, "admin/tenant_new.html", h.setSessionData(c, gin.H{
			"ActiveMenu": "tenants",
			"Error":      "Name is required",
		}))
		return
	}

	t, err := h.tenantService.CreateSimple(c.Request.Context(), name, plan)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "admin/tenant_new.html", h.setSessionData(c, gin.H{
			"ActiveMenu": "tenants",
			"Error":      err.Error(),
		}))
		return
	}

	c.Redirect(http.StatusFound, "/admin/tenants/"+t.UUID+"?created=1")
}

// TenantDetail shows tenant details
func (h *AdminWebHandler) TenantDetail(c *gin.Context) {
	session := h.getSession(c)
	uuid := c.Param("uuid")

	t, err := h.tenantService.GetByUUID(c.Request.Context(), uuid)
	if err != nil || t == nil {
		c.HTML(http.StatusNotFound, "admin/error.html", h.setSessionData(c, gin.H{
			"ActiveMenu": "tenants",
			"Error":      "Tenant not found",
		}))
		return
	}

	// Check access permission
	if !session.IsSuperAdmin() && !session.CanAccessTenant(t.ID) {
		c.Redirect(http.StatusFound, "/admin")
		return
	}

	rules, _ := h.ruleService.GetSystemRulesWithSettings(c.Request.Context(), t.ID)
	customRules, _ := h.ruleService.GetCustomRules(c.Request.Context(), t.ID)

	showAPIKey := c.Query("created") == "1"

	c.HTML(http.StatusOK, "admin/tenant_detail.html", h.setSessionData(c, gin.H{
		"ActiveMenu":  "tenants",
		"Tenant":      t,
		"Rules":       rules,
		"CustomRules": customRules,
		"ShowAPIKey":  showAPIKey,
	}))
}

// TenantEditForm shows the tenant edit form
func (h *AdminWebHandler) TenantEditForm(c *gin.Context) {
	session := h.getSession(c)
	uuid := c.Param("uuid")

	t, err := h.tenantService.GetByUUID(c.Request.Context(), uuid)
	if err != nil || t == nil {
		c.HTML(http.StatusNotFound, "admin/error.html", h.setSessionData(c, gin.H{
			"ActiveMenu": "tenants",
			"Error":      "Tenant not found",
		}))
		return
	}

	if !session.IsSuperAdmin() && !session.CanAccessTenant(t.ID) {
		c.Redirect(http.StatusFound, "/admin")
		return
	}

	c.HTML(http.StatusOK, "admin/tenant_edit.html", h.setSessionData(c, gin.H{
		"ActiveMenu": "tenants",
		"Tenant":     t,
	}))
}

// TenantUpdate updates a tenant
func (h *AdminWebHandler) TenantUpdate(c *gin.Context) {
	session := h.getSession(c)
	uuid := c.Param("uuid")

	t, err := h.tenantService.GetByUUID(c.Request.Context(), uuid)
	if err != nil || t == nil {
		c.HTML(http.StatusNotFound, "admin/error.html", h.setSessionData(c, gin.H{
			"ActiveMenu": "tenants",
			"Error":      "Tenant not found",
		}))
		return
	}

	if !session.IsSuperAdmin() && !session.CanAccessTenant(t.ID) {
		c.Redirect(http.StatusFound, "/admin")
		return
	}

	name := c.PostForm("name")
	status := c.PostForm("status")
	plan := c.PostForm("plan")

	if name != "" {
		t.Name = name
	}
	if status != "" && session.IsSuperAdmin() {
		t.Status = models.TenantStatus(status)
	}
	if plan != "" && session.IsSuperAdmin() {
		t.Plan = models.TenantPlan(plan)
	}

	err = h.tenantService.UpdateDirect(c.Request.Context(), t)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "admin/tenant_edit.html", h.setSessionData(c, gin.H{
			"ActiveMenu": "tenants",
			"Tenant":     t,
			"Error":      err.Error(),
		}))
		return
	}

	c.Redirect(http.StatusFound, "/admin/tenants/"+uuid)
}

// TenantRegenerateKey regenerates the API key
func (h *AdminWebHandler) TenantRegenerateKey(c *gin.Context) {
	uuid := c.Param("uuid")

	newKey, err := h.tenantService.RegenerateAPIKey(c.Request.Context(), uuid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.HTML(http.StatusOK, "admin/partials/api_key.html", gin.H{
		"APIKey": newKey,
	})
}

// TenantDelete deletes a tenant (super admin only)
func (h *AdminWebHandler) TenantDelete(c *gin.Context) {
	uuid := c.Param("uuid")

	err := h.tenantService.Delete(c.Request.Context(), uuid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if c.GetHeader("HX-Request") == "true" {
		c.Header("HX-Redirect", "/admin/tenants")
		c.Status(http.StatusOK)
		return
	}

	c.Redirect(http.StatusFound, "/admin/tenants")
}

// ToggleRule toggles a rule for a tenant
func (h *AdminWebHandler) ToggleRule(c *gin.Context) {
	session := h.getSession(c)
	uuid := c.Param("uuid")
	ruleCode := c.Param("code")

	t, err := h.tenantService.GetByUUID(c.Request.Context(), uuid)
	if err != nil || t == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tenant not found"})
		return
	}

	if !session.IsSuperAdmin() && !session.CanAccessTenant(t.ID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	rules, _ := h.ruleService.GetSystemRulesWithSettings(c.Request.Context(), t.ID)
	var currentEnabled bool
	for _, r := range rules {
		if r.RuleCode == ruleCode {
			currentEnabled = r.IsEnabled
			break
		}
	}

	newEnabled := !currentEnabled
	err = h.ruleService.SetSystemRuleSetting(c.Request.Context(), t.ID, ruleCode, newEnabled, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.HTML(http.StatusOK, "admin/partials/rule_toggle.html", gin.H{
		"TenantUUID": uuid,
		"RuleCode":   ruleCode,
		"IsEnabled":  newEnabled,
	})
}

// SystemRuleList shows system rules (super admin only)
func (h *AdminWebHandler) SystemRuleList(c *gin.Context) {
	rules, _ := h.ruleService.GetSystemRules(c.Request.Context())

	c.HTML(http.StatusOK, "admin/rules.html", h.setSessionData(c, gin.H{
		"ActiveMenu": "rules",
		"Rules":      rules,
	}))
}

// AdminList shows the admin list (super admin only)
func (h *AdminWebHandler) AdminList(c *gin.Context) {
	admins, total, _ := h.adminService.List(c.Request.Context(), 100, 0)

	// Get tenant names for tenant admins
	adminResponses := make([]*models.AdminResponse, len(admins))
	for i, a := range admins {
		resp := a.ToResponse()
		if a.TenantID.Valid {
			t, _ := h.tenantService.GetByID(c.Request.Context(), uint64(a.TenantID.Int64))
			if t != nil {
				resp.TenantName = t.Name
			}
		}
		adminResponses[i] = resp
	}

	c.HTML(http.StatusOK, "admin/admins.html", h.setSessionData(c, gin.H{
		"ActiveMenu":  "admins",
		"Admins":      adminResponses,
		"TotalAdmins": total,
	}))
}

// AdminNewForm shows the new admin form (super admin only)
func (h *AdminWebHandler) AdminNewForm(c *gin.Context) {
	tenants, _ := h.tenantService.ListSimple(c.Request.Context(), 100, 0)

	c.HTML(http.StatusOK, "admin/admin_new.html", h.setSessionData(c, gin.H{
		"ActiveMenu": "admins",
		"Tenants":    tenants,
	}))
}

// AdminCreate creates a new admin (super admin only)
func (h *AdminWebHandler) AdminCreate(c *gin.Context) {
	email := c.PostForm("email")
	password := c.PostForm("password")
	name := c.PostForm("name")
	role := c.PostForm("role")
	tenantIDStr := c.PostForm("tenant_id")

	if email == "" || password == "" || name == "" || role == "" {
		tenants, _ := h.tenantService.ListSimple(c.Request.Context(), 100, 0)
		c.HTML(http.StatusBadRequest, "admin/admin_new.html", h.setSessionData(c, gin.H{
			"ActiveMenu": "admins",
			"Error":      "All fields are required",
			"Tenants":    tenants,
		}))
		return
	}

	req := &models.CreateAdminRequest{
		Email:    email,
		Password: password,
		Name:     name,
		Role:     models.AdminRole(role),
	}

	if role == string(models.AdminRoleTenant) && tenantIDStr != "" {
		var tenantID uint64
		if _, err := fmt.Sscanf(tenantIDStr, "%d", &tenantID); err == nil {
			req.TenantID = &tenantID
		}
	}

	_, err := h.adminService.Create(c.Request.Context(), req)
	if err != nil {
		tenants, _ := h.tenantService.ListSimple(c.Request.Context(), 100, 0)
		c.HTML(http.StatusInternalServerError, "admin/admin_new.html", h.setSessionData(c, gin.H{
			"ActiveMenu": "admins",
			"Error":      err.Error(),
			"Tenants":    tenants,
		}))
		return
	}

	c.Redirect(http.StatusFound, "/admin/admins")
}

// AdminEditForm shows the admin edit form (super admin only)
func (h *AdminWebHandler) AdminEditForm(c *gin.Context) {
	var adminID uint64
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &adminID); err != nil {
		c.HTML(http.StatusBadRequest, "admin/error.html", h.setSessionData(c, gin.H{
			"Error": "Invalid admin ID",
		}))
		return
	}

	a, err := h.adminService.GetByID(c.Request.Context(), adminID)
	if err != nil || a == nil {
		c.HTML(http.StatusNotFound, "admin/error.html", h.setSessionData(c, gin.H{
			"Error": "Admin not found",
		}))
		return
	}

	tenants, _ := h.tenantService.ListSimple(c.Request.Context(), 100, 0)

	c.HTML(http.StatusOK, "admin/admin_edit.html", h.setSessionData(c, gin.H{
		"ActiveMenu": "admins",
		"Admin":      a,
		"Tenants":    tenants,
	}))
}

// AdminUpdate updates an admin (super admin only)
func (h *AdminWebHandler) AdminUpdate(c *gin.Context) {
	var adminID uint64
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &adminID); err != nil {
		c.HTML(http.StatusBadRequest, "admin/error.html", h.setSessionData(c, gin.H{
			"Error": "Invalid admin ID",
		}))
		return
	}

	email := c.PostForm("email")
	password := c.PostForm("password")
	name := c.PostForm("name")
	role := c.PostForm("role")
	status := c.PostForm("status")
	tenantIDStr := c.PostForm("tenant_id")

	req := &models.UpdateAdminRequest{
		Email:  email,
		Name:   name,
		Role:   models.AdminRole(role),
		Status: models.AdminStatus(status),
	}

	if password != "" {
		req.Password = password
	}

	if role == string(models.AdminRoleTenant) && tenantIDStr != "" {
		var tenantID uint64
		if _, err := fmt.Sscanf(tenantIDStr, "%d", &tenantID); err == nil {
			req.TenantID = &tenantID
		}
	}

	_, err := h.adminService.Update(c.Request.Context(), adminID, req)
	if err != nil {
		a, _ := h.adminService.GetByID(c.Request.Context(), adminID)
		tenants, _ := h.tenantService.ListSimple(c.Request.Context(), 100, 0)
		c.HTML(http.StatusInternalServerError, "admin/admin_edit.html", h.setSessionData(c, gin.H{
			"ActiveMenu": "admins",
			"Error":      err.Error(),
			"Admin":      a,
			"Tenants":    tenants,
		}))
		return
	}

	c.Redirect(http.StatusFound, "/admin/admins")
}

// AdminDelete deletes an admin (super admin only)
func (h *AdminWebHandler) AdminDelete(c *gin.Context) {
	var adminID uint64
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &adminID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid admin ID"})
		return
	}

	session := h.getSession(c)
	if session.AdminID == adminID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot delete yourself"})
		return
	}

	err := h.adminService.Delete(c.Request.Context(), adminID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if c.GetHeader("HX-Request") == "true" {
		c.Header("HX-Redirect", "/admin/admins")
		c.Status(http.StatusOK)
		return
	}

	c.Redirect(http.StatusFound, "/admin/admins")
}

// LogList shows the detection logs list
func (h *AdminWebHandler) LogList(c *gin.Context) {
	session := h.getSession(c)

	// Parse query parameters
	pageStr := c.DefaultQuery("page", "1")
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}

	scanType := c.Query("scan_type")
	tenantIDStr := c.Query("tenant_id")

	var tenantID *uint64
	if session.IsSuperAdmin() {
		if tenantIDStr != "" {
			if id, err := strconv.ParseUint(tenantIDStr, 10, 64); err == nil {
				tenantID = &id
			}
		}
	} else if session.TenantID != nil {
		tenantID = session.TenantID
	}

	// Get logs
	logsResp, err := h.logService.List(c.Request.Context(), tenantID, page, 20, scanType)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "admin/error.html", h.setSessionData(c, gin.H{
			"Error": "Failed to load logs: " + err.Error(),
		}))
		return
	}

	// Get tenant names for display
	for _, log := range logsResp.Logs {
		t, _ := h.tenantService.GetByID(c.Request.Context(), log.TenantID)
		if t != nil {
			log.TenantName = t.Name
		}
	}

	// Get tenant list for filter (super admin only)
	var tenants []*models.Tenant
	if session.IsSuperAdmin() {
		tenants, _ = h.tenantService.ListSimple(c.Request.Context(), 100, 0)
	}

	// Calculate pagination
	totalPages := int(logsResp.Pagination.Total) / logsResp.Pagination.Limit
	if int(logsResp.Pagination.Total)%logsResp.Pagination.Limit > 0 {
		totalPages++
	}

	c.HTML(http.StatusOK, "admin/logs.html", h.setSessionData(c, gin.H{
		"ActiveMenu":       "logs",
		"Logs":             logsResp.Logs,
		"Page":             page,
		"TotalPages":       totalPages,
		"TotalLogs":        logsResp.Pagination.Total,
		"Tenants":          tenants,
		"SelectedTenantID": tenantIDStr,
		"SelectedScanType": scanType,
	}))
}

// LogDetail shows the detection log detail
func (h *AdminWebHandler) LogDetail(c *gin.Context) {
	session := h.getSession(c)

	var logID uint64
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &logID); err != nil {
		c.HTML(http.StatusBadRequest, "admin/error.html", h.setSessionData(c, gin.H{
			"Error": "Invalid log ID",
		}))
		return
	}

	log, err := h.logService.GetByID(c.Request.Context(), logID)
	if err != nil || log == nil {
		c.HTML(http.StatusNotFound, "admin/error.html", h.setSessionData(c, gin.H{
			"Error": "Log not found",
		}))
		return
	}

	// Check access permission
	if !session.IsSuperAdmin() && (session.TenantID == nil || *session.TenantID != log.TenantID) {
		c.Redirect(http.StatusFound, "/admin")
		return
	}

	// Get tenant name
	var tenantName string
	t, _ := h.tenantService.GetByID(c.Request.Context(), log.TenantID)
	if t != nil {
		tenantName = t.Name
	}

	logResp := log.ToResponse(true)
	logResp.TenantName = tenantName

	c.HTML(http.StatusOK, "admin/log_detail.html", h.setSessionData(c, gin.H{
		"ActiveMenu": "logs",
		"Log":        logResp,
	}))
}
