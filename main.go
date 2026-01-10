package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"

	"manty-dlp/api"
	"manty-dlp/config"
	"manty-dlp/detector"
	"manty-dlp/internal/admin"
	"manty-dlp/internal/detectionlog"
	"manty-dlp/internal/rule"
	"manty-dlp/internal/tenant"
	"manty-dlp/parser"
	"manty-dlp/pkg/cache"
	"manty-dlp/pkg/database"
)

var (
	version = "1.0.0"
)

func main() {
	// Parse command line flags
	port := flag.String("port", "", "Server port (overrides env)")
	ocrEnabled := flag.Bool("ocr", true, "Enable OCR")
	ocrLang := flag.String("ocr-lang", "kor+eng", "OCR languages")
	flag.Parse()

	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	// Load configuration
	cfg := config.DefaultConfig()
	if *port != "" {
		cfg.Server.Port = *port
	}
	cfg.OCR.Enabled = *ocrEnabled
	cfg.OCR.Language = *ocrLang

	logger.Info("Starting Manty DLP Service",
		zap.String("version", version),
		zap.String("port", cfg.Server.Port),
	)

	// Initialize MySQL
	db, err := database.NewMySQL(database.MySQLConfig{
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		Database:        cfg.Database.Database,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	})
	if err != nil {
		logger.Fatal("Failed to connect to MySQL", zap.Error(err))
	}
	defer db.Close()
	logger.Info("Connected to MySQL",
		zap.String("host", cfg.Database.Host),
		zap.String("database", cfg.Database.Database),
	)

	// Initialize Redis (optional)
	var redisCache *cache.RedisCache
	if cfg.Redis.Enabled {
		redisCache, err = cache.NewRedisCache(cache.RedisConfig{
			Host:     cfg.Redis.Host,
			Port:     cfg.Redis.Port,
			Password: cfg.Redis.Password,
			DB:       cfg.Redis.DB,
		}, "manty-dlp")
		if err != nil {
			logger.Warn("Failed to connect to Redis, running without cache", zap.Error(err))
			redisCache = nil
		} else {
			defer redisCache.Close()
			logger.Info("Connected to Redis",
				zap.String("host", cfg.Redis.Host),
			)
		}
	}

	// Initialize repositories
	adminRepo := admin.NewRepository(db)
	tenantRepo := tenant.NewRepository(db)
	ruleRepo := rule.NewRepository(db)
	logRepo := detectionlog.NewRepository(db)

	// Initialize services
	adminService := admin.NewService(adminRepo)
	tenantService := tenant.NewService(tenantRepo, redisCache)
	ruleService := rule.NewService(ruleRepo, redisCache)
	logService := detectionlog.NewService(logRepo)

	// Initialize parser manager
	parserMgr := parser.NewManager(&cfg.OCR)

	// Initialize detector factory
	detectorFactory := detector.NewTenantDetectorFactory(&cfg.Detector, ruleService)

	// Log feature status
	logger.Info("Features enabled",
		zap.Bool("korean_pii", cfg.Detector.EnableKoreanPII),
		zap.Bool("global_pii", cfg.Detector.EnableGlobalPII),
		zap.Bool("ocr", parserMgr.IsOCREnabled()),
		zap.Bool("redis_cache", redisCache != nil),
	)

	// Initialize router
	router := api.NewRouter(
		logger,
		cfg,
		detectorFactory,
		parserMgr,
		adminService,
		tenantService,
		ruleService,
		logService,
	)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := router.Run(cfg.Server.Port); err != nil {
			logger.Fatal("Server failed", zap.Error(err))
		}
	}()

	<-quit
	logger.Info("Shutting down server...")
}
