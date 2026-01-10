package api

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"manty-dlp/api/handlers"
	"manty-dlp/api/middleware"
	"manty-dlp/config"
	"manty-dlp/detector"
	"manty-dlp/internal/rule"
	"manty-dlp/internal/tenant"
	"manty-dlp/parser"
)

type Router struct {
	engine          *gin.Engine
	logger          *zap.Logger
	cfg             *config.Config
	detectorFactory *detector.TenantDetectorFactory
	parserMgr       *parser.Manager
	tenantService   *tenant.Service
	ruleService     *rule.Service
}

func NewRouter(
	logger *zap.Logger,
	cfg *config.Config,
	detectorFactory *detector.TenantDetectorFactory,
	parserMgr *parser.Manager,
	tenantService *tenant.Service,
	ruleService *rule.Service,
) *Router {
	gin.SetMode(gin.ReleaseMode)

	r := &Router{
		engine:          gin.New(),
		logger:          logger,
		cfg:             cfg,
		detectorFactory: detectorFactory,
		parserMgr:       parserMgr,
		tenantService:   tenantService,
		ruleService:     ruleService,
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

func (r *Router) setupRoutes() {
	// Health check
	healthHandler := handlers.NewHealthHandler("1.0.0", r.parserMgr)
	r.engine.GET("/health", healthHandler.Health)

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
		scanHandler := handlers.NewScanHandler(r.detectorFactory, r.parserMgr)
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
