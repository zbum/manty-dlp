package api

import (
	"html/template"
	"os"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"manty-dlp/api/handlers"
	"manty-dlp/api/middleware"
	"manty-dlp/config"
	"manty-dlp/detector"
	"manty-dlp/internal/admin"
	"manty-dlp/internal/detectionlog"
	"manty-dlp/internal/rule"
	"manty-dlp/internal/tenant"
	"manty-dlp/parser"
	webHandlers "manty-dlp/web/handlers"
)

type Router struct {
	engine          *gin.Engine
	logger          *zap.Logger
	cfg             *config.Config
	detectorFactory *detector.TenantDetectorFactory
	parserMgr       *parser.Manager
	adminService    *admin.Service
	tenantService   *tenant.Service
	ruleService     *rule.Service
	logService      *detectionlog.Service
}

func NewRouter(
	logger *zap.Logger,
	cfg *config.Config,
	detectorFactory *detector.TenantDetectorFactory,
	parserMgr *parser.Manager,
	adminService *admin.Service,
	tenantService *tenant.Service,
	ruleService *rule.Service,
	logService *detectionlog.Service,
) *Router {
	gin.SetMode(gin.ReleaseMode)

	r := &Router{
		engine:          gin.New(),
		logger:          logger,
		cfg:             cfg,
		detectorFactory: detectorFactory,
		parserMgr:       parserMgr,
		adminService:    adminService,
		tenantService:   tenantService,
		ruleService:     ruleService,
		logService:      logService,
	}

	r.setupMiddleware()
	r.setupRoutes()

	return r
}

func (r *Router) setupMiddleware() {
	r.engine.Use(middleware.CORS())
	r.engine.Use(middleware.Logger(r.logger))
	r.engine.Use(middleware.Recovery(r.logger))
}

func (r *Router) loadTemplates() {
	funcMap := template.FuncMap{
		"dict": func(values ...interface{}) map[string]interface{} {
			if len(values)%2 != 0 {
				return nil
			}
			dict := make(map[string]interface{}, len(values)/2)
			for i := 0; i < len(values); i += 2 {
				key, ok := values[i].(string)
				if !ok {
					continue
				}
				dict[key] = values[i+1]
			}
			return dict
		},
		"mul": func(a, b float64) float64 {
			return a * b
		},
		"add": func(a, b int) int {
			return a + b
		},
		"iterate": func(count int) []int {
			result := make([]int, count)
			for i := 0; i < count; i++ {
				result[i] = i
			}
			return result
		},
	}

	tmpl := template.New("").Funcs(funcMap)

	// Load layout templates
	tmpl = template.Must(tmpl.ParseGlob("web/templates/layout/*.html"))

	// Load admin templates with custom names
	adminTemplates := []string{
		"web/templates/admin/login.html",
		"web/templates/admin/dashboard.html",
		"web/templates/admin/tenants.html",
		"web/templates/admin/tenant_new.html",
		"web/templates/admin/tenant_detail.html",
		"web/templates/admin/tenant_edit.html",
		"web/templates/admin/rules.html",
		"web/templates/admin/error.html",
		"web/templates/admin/admins.html",
		"web/templates/admin/admin_new.html",
		"web/templates/admin/admin_edit.html",
		"web/templates/admin/logs.html",
		"web/templates/admin/log_detail.html",
	}
	for _, path := range adminTemplates {
		name := path[len("web/templates/"):] // "admin/login.html"
		content, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}
		tmpl = template.Must(tmpl.New(name).Parse(string(content)))
	}

	// Load partials
	partialTemplates := []string{
		"web/templates/admin/partials/api_key.html",
		"web/templates/admin/partials/rule_toggle.html",
	}
	for _, path := range partialTemplates {
		name := path[len("web/templates/"):] // "admin/partials/api_key.html"
		content, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}
		tmpl = template.Must(tmpl.New(name).Parse(string(content)))
	}

	r.engine.SetHTMLTemplate(tmpl)
}

func (r *Router) setupRoutes() {
	// Load HTML templates
	r.loadTemplates()

	// Health check
	healthHandler := handlers.NewHealthHandler("1.0.0", r.parserMgr)
	r.engine.GET("/health", healthHandler.Health)

	// Admin Web UI
	adminWebHandler := webHandlers.NewAdminWebHandler(r.adminService, r.tenantService, r.ruleService, r.logService)
	adminWeb := r.engine.Group("/admin")
	{
		adminWeb.GET("/login", adminWebHandler.LoginPage)
		adminWeb.POST("/login", adminWebHandler.Login)
		adminWeb.GET("/logout", adminWebHandler.Logout)

		// Protected admin routes
		protected := adminWeb.Group("")
		protected.Use(adminWebHandler.AuthRequired())
		{
			protected.GET("", adminWebHandler.Dashboard)
			protected.GET("/tenants", adminWebHandler.TenantList)
			protected.GET("/tenants/new", adminWebHandler.SuperAdminRequired(), adminWebHandler.TenantNewForm)
			protected.POST("/tenants", adminWebHandler.SuperAdminRequired(), adminWebHandler.TenantCreate)
			protected.GET("/tenants/:uuid", adminWebHandler.TenantDetail)
			protected.GET("/tenants/:uuid/edit", adminWebHandler.TenantEditForm)
			protected.POST("/tenants/:uuid", adminWebHandler.TenantUpdate)
			protected.DELETE("/tenants/:uuid", adminWebHandler.SuperAdminRequired(), adminWebHandler.TenantDelete)
			protected.POST("/tenants/:uuid/regenerate-key", adminWebHandler.TenantRegenerateKey)
			protected.POST("/tenants/:uuid/rules/:code/toggle", adminWebHandler.ToggleRule)
			protected.GET("/rules", adminWebHandler.SystemRuleList)

			// Detection logs
			protected.GET("/logs", adminWebHandler.LogList)
			protected.GET("/logs/:id", adminWebHandler.LogDetail)

			// Admin management (super admin only)
			admins := protected.Group("/admins")
			admins.Use(adminWebHandler.SuperAdminRequired())
			{
				admins.GET("", adminWebHandler.AdminList)
				admins.GET("/new", adminWebHandler.AdminNewForm)
				admins.POST("", adminWebHandler.AdminCreate)
				admins.GET("/:id/edit", adminWebHandler.AdminEditForm)
				admins.POST("/:id", adminWebHandler.AdminUpdate)
				admins.DELETE("/:id", adminWebHandler.AdminDelete)
			}
		}
	}

	// API v1
	v1 := r.engine.Group("/api/v1")

	// Admin routes (X-Admin-Key required)
	admin := v1.Group("/admin")
	admin.Use(middleware.AdminAuth(r.cfg.Admin.APIKey))
	{
		tenantHandler := handlers.NewTenantHandler(r.tenantService)

		tenants := admin.Group("/tenants")
		{
			tenants.GET("", tenantHandler.List)
			tenants.POST("", tenantHandler.Create)
			tenants.GET("/:uuid", tenantHandler.Get)
			tenants.PUT("/:uuid", tenantHandler.Update)
			tenants.DELETE("/:uuid", tenantHandler.Delete)
			tenants.POST("/:uuid/regenerate-key", tenantHandler.RegenerateAPIKey)
		}
	}

	// Authenticated routes (X-API-Key required)
	authenticated := v1.Group("")
	authenticated.Use(middleware.APIKeyAuth(r.tenantService))
	{
		// Scan endpoints
		scanHandler := handlers.NewScanHandler(r.detectorFactory, r.parserMgr, r.logService)
		scan := authenticated.Group("/scan")
		{
			scan.POST("/text", scanHandler.ScanText)
			scan.POST("/file", scanHandler.ScanFile)
			scan.POST("/files", scanHandler.ScanMultiple)
		}

		// Rule endpoints
		ruleHandler := handlers.NewRuleHandler(r.ruleService)
		rules := authenticated.Group("/rules")
		{
			rules.GET("/system", ruleHandler.GetSystemRules)
			rules.PUT("/system/:code", ruleHandler.UpdateSystemRuleSetting)
			rules.PUT("/system/batch", ruleHandler.BatchUpdateSystemRuleSettings)

			rules.GET("/custom", ruleHandler.GetCustomRules)
			rules.POST("/custom", ruleHandler.CreateCustomRule)
			rules.PUT("/custom/:code", ruleHandler.UpdateCustomRule)
			rules.DELETE("/custom/:code", ruleHandler.DeleteCustomRule)
			rules.POST("/custom/test", ruleHandler.TestCustomRule)
		}
	}
}

func (r *Router) Engine() *gin.Engine {
	return r.engine
}

func (r *Router) Run(addr string) error {
	r.logger.Info("Starting server", zap.String("addr", addr))
	return r.engine.Run(addr)
}
