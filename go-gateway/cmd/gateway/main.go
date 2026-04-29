package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"llm-gateway/internal/config"
	"llm-gateway/internal/handler"
	"llm-gateway/internal/middleware"
	"llm-gateway/internal/provider"
	"llm-gateway/internal/provider/anthropic"
	"llm-gateway/internal/provider/azure"
	"llm-gateway/internal/provider/google"
	"llm-gateway/internal/provider/ollama"
	"llm-gateway/internal/provider/openai"
	"llm-gateway/internal/repo"
	"llm-gateway/internal/router"
	"llm-gateway/internal/service"
)

func main() {
	configPath := flag.String("config", "configs/config.dev.yaml", "config file path")
	flag.Parse()

	// --- Config ---
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	// --- Logger ---
	logger := initLogger(cfg.Logging.Level)
	defer logger.Sync()

	// --- Database ---
	db, err := gorm.Open(postgres.Open(cfg.Database.DSN), &gorm.Config{})
	if err != nil {
		logger.Fatal("connect database", zap.Error(err))
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.Database.ConnMaxLifetime)
	logger.Info("database connected")

	// --- Redis ---
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
		PoolSize: cfg.Redis.PoolSize,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		logger.Fatal("connect redis", zap.Error(err))
	}
	logger.Info("redis connected")

	// --- Repos ---
	tenantRepo := repo.NewTenantRepo(db)
	modelRepo := repo.NewModelRepo(db)
	providerRepo := repo.NewProviderRepo(db)
	apiKeyRepo := repo.NewApiKeyRepo(db)
	logRepo := repo.NewLogRepo(db)
	billingRepo := repo.NewBillingRepo(db)
	budgetRepo := repo.NewBudgetRepo(db)
	alertRuleRepo := repo.NewAlertRuleRepo(db)
	alertHistoryRepo := repo.NewAlertHistoryRepo(db)
	abExpRepo := repo.NewABExperimentRepo(db)
	abResultRepo := repo.NewABResultRepo(db)
	semanticCacheRepo := repo.NewSemanticCacheRepo(db)
	adminUserRepo := repo.NewAdminUserRepo(db)
	contentFilterRepo := repo.NewContentFilterRepo(db)
	webhookConfigRepo := repo.NewWebhookConfigRepo(db)
	auditLogRepo := repo.NewAuditLogRepo(db)
	ipRuleRepo := repo.NewIPRuleRepo(db)
	promptGuardRuleRepo := repo.NewPromptGuardRuleRepo(db)
	promptGuardLogRepo := repo.NewPromptGuardLogRepo(db)

	// --- Provider Registry ---
	registry := provider.NewRegistry()
	registerProviders(db, registry, logger)

	// --- Phase 2 Router Engine ---
	engine := router.NewEngine(&router.EngineConfig{
		ModelRepo:    modelRepo,
		ProviderRepo: providerRepo,
		Registry:     registry,
		Logger:       logger,
		RouterCfg:    &cfg.Router,
	})

	// 注册已知 Provider 到健康检查器
	providers, _ := providerRepo.ListActive()
	for _, p := range providers {
		engine.RegisterProvider(p.ID)
	}

	// 启动后台健康检查
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if cfg.Router.HealthCheck.Enabled {
		engine.StartHealthCheck(ctx)
		logger.Info("health checker started")
	}

	// --- Phase 3: Budget & Billing Services ---
	budgetSvc := service.NewBudgetService(rdb, budgetRepo, logger)
	billingSvc := service.NewBillingService(billingRepo, modelRepo, logger, cfg.Billing.MarkupRate)

	// --- Phase 4: Alert Service ---
	alertSvc := service.NewAlertService(alertRuleRepo, alertHistoryRepo, billingRepo, logRepo, budgetRepo, tenantRepo, logger)
	if cfg.Alert.Enabled {
		alertSvc.Start(ctx, cfg.Alert.IntervalSec)
		logger.Info("alert evaluator started", zap.Int("interval_sec", cfg.Alert.IntervalSec))
	}

	// --- Phase 4: A/B Experiment Service ---
	abSvc := service.NewABService(abExpRepo, abResultRepo, logger)

	// --- Phase 5: Semantic Cache Service ---
	cacheSvc := service.NewSemanticCacheService(semanticCacheRepo, cfg.SemanticCache, logger)
	if cfg.SemanticCache.Enabled {
		cacheSvc.Start(ctx)
		logger.Info("semantic cache service started")
	}

	// --- Phase 5: Content Filter Service ---
	filterSvc := service.NewContentFilterService(contentFilterRepo, logger)

	// --- Phase 5: Webhook Service ---
	webhookSvc := service.NewWebhookService(webhookConfigRepo, cfg.Webhook, logger)

	// --- Security S2: Prompt Guard Service ---
	var promptGuardSvc *service.PromptGuardService
	if cfg.Security.PromptGuard.Enabled {
		promptGuardSvc = service.NewPromptGuardService(promptGuardRuleRepo, promptGuardLogRepo, logger)
		logger.Info("prompt guard service enabled")
	}

	// --- Security S2: IP Access Middleware ---
	var ipAccess *middleware.IPAccessMiddleware
	if cfg.Security.IPAccess.Enabled {
		ipAccess = middleware.NewIPAccessMiddleware(ipRuleRepo, logger)
		logger.Info("ip access control enabled")
	}

	// --- Service ---
	chatSvc := service.NewChatService(engine, logRepo, budgetSvc, billingSvc, alertSvc, abSvc, cacheSvc, filterSvc, webhookSvc, logger)
	if promptGuardSvc != nil {
		chatSvc.SetPromptGuard(promptGuardSvc)
	}

	// --- Rate Limiter ---
	rateLimiter := middleware.NewRateLimiter(rdb, &cfg.RateLimit)

	// --- Gin ---
	if cfg.Logging.Level != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(middleware.Recovery(logger))
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(&cfg.Security.CORS))
	r.Use(middleware.Logger(logger))
	if cfg.Metrics.Enabled {
		r.Use(middleware.Metrics())
	}

	// Health & Metrics endpoints (no auth)
	healthH := handler.NewHealthHandler(db, rdb)
	r.GET("/healthz", healthH.Healthz)
	r.GET("/readyz", healthH.Readyz)
	if cfg.Metrics.Enabled {
		r.GET("/metrics", gin.WrapH(promhttp.Handler()))
		logger.Info("prometheus metrics enabled at /metrics")
	}

	// API routes (auth + rate limit + budget check)
	api := r.Group("/v1")
	api.Use(middleware.Auth(db))
	api.Use(rateLimiter.Middleware())

	// Security S2: IP access control (tenant-level, after Auth extracts tenant)
	if ipAccess != nil {
		api.Use(ipAccess.TenantMiddleware())
	}

	// 多模态请求体大小限制
	maxBody := cfg.Multimodal.MaxBodySize
	if maxBody <= 0 {
		maxBody = 25 * 1024 * 1024 // 25MB default
	}
	api.Use(middleware.BodySizeLimit(maxBody))

	if cfg.Billing.Enabled {
		api.Use(middleware.BudgetCheck(budgetSvc, billingSvc))
		logger.Info("budget check middleware enabled")
	}

	chatH := handler.NewChatHandler(chatSvc, logger)
	modelsH := handler.NewModelsHandler(modelRepo)
	fileH := handler.NewFileUploadHandler(cfg.Multimodal.MaxFileSize)

	api.POST("/chat/completions", chatH.ChatCompletion)
	api.GET("/models", modelsH.ListModels)
	api.POST("/files/upload", fileH.Upload)
	api.POST("/files/from-url", fileH.FromURL)

	// --- Admin API routes ---
	// 公开登录端点
	adminAuthH := handler.NewAdminAuthHandler(adminUserRepo, auditLogRepo, cfg.JWT.Secret, cfg.JWT.ExpireHour)
	loginGuard := service.NewLoginGuard(rdb, &cfg.Security.Login)
	adminAuthH.SetLoginGuard(loginGuard)
	adminAuthH.SetRedis(rdb)
	r.POST("/admin/v1/login", adminAuthH.Login)

	// 需要认证的 admin 路由
	admin := r.Group("/admin/v1")
	admin.Use(middleware.JWTAuth(cfg.JWT.Secret, cfg.Admin.Token, rdb))

	adminTenantH := handler.NewAdminTenantHandler(tenantRepo, budgetRepo)
	admin.POST("/tenants", adminTenantH.CreateTenant)
	admin.GET("/tenants/:id", adminTenantH.GetTenant)
	admin.GET("/tenants", adminTenantH.ListTenants)
	admin.PUT("/tenants/:id/budget", adminTenantH.UpdateBudget)

	adminKeyH := handler.NewAdminApiKeyHandler(apiKeyRepo, tenantRepo)
	admin.POST("/tenants/:id/keys", adminKeyH.CreateKey)
	admin.DELETE("/tenants/:id/keys/:keyId", adminKeyH.RevokeKey)
	admin.GET("/tenants/:id/keys", adminKeyH.ListKeys)

	adminProviderH := handler.NewAdminProviderHandler(providerRepo)
	admin.GET("/providers", adminProviderH.ListProviders)
	admin.POST("/providers", adminProviderH.CreateProvider)
	admin.PUT("/providers/:id/status", adminProviderH.UpdateProviderStatus)

	adminModelH := handler.NewAdminModelHandler(modelRepo)
	admin.GET("/models", adminModelH.ListModelsAdmin)
	admin.POST("/models", adminModelH.CreateModel)
	admin.PUT("/models/:id", adminModelH.UpdateModel)

	adminBillingH := handler.NewAdminBillingHandler(billingRepo, logRepo, providerRepo, alertHistoryRepo)
	admin.GET("/billing/summary", adminBillingH.BillingSummary)
	admin.GET("/billing/usage", adminBillingH.BillingUsage)
	admin.GET("/dashboard/metrics", adminBillingH.DashboardMetrics)
	admin.GET("/dashboard/realtime", adminBillingH.DashboardRealtime)
	admin.GET("/dashboard/trend", adminBillingH.DashboardTrend)
	admin.GET("/dashboard/alerts", adminBillingH.RecentAlerts)
	admin.GET("/providers/health", adminBillingH.ProvidersHealth)

	adminAlertH := handler.NewAdminAlertHandler(alertRuleRepo, alertHistoryRepo)
	admin.GET("/alerts", adminAlertH.ListRules)
	admin.POST("/alerts", adminAlertH.CreateRule)
	admin.PUT("/alerts/:id", adminAlertH.UpdateRule)
	admin.DELETE("/alerts/:id", adminAlertH.DeleteRule)
	admin.PUT("/alerts/:id/toggle", adminAlertH.ToggleRule)
	admin.GET("/alerts/history", adminAlertH.ListHistory)
	admin.PUT("/alerts/history/:id/resolve", adminAlertH.ResolveAlert)

	adminABH := handler.NewAdminABHandler(abExpRepo, abResultRepo)
	admin.GET("/experiments", adminABH.ListExperiments)
	admin.POST("/experiments", adminABH.CreateExperiment)
	admin.PUT("/experiments/:id", adminABH.UpdateExperiment)
	admin.DELETE("/experiments/:id", adminABH.DeleteExperiment)
	admin.PUT("/experiments/:id/status", adminABH.UpdateStatus)
	admin.GET("/experiments/:id/results", adminABH.GetResults)

	// Phase 5: Auth & User Management
	admin.GET("/auth/me", adminAuthH.GetCurrentUser)
	admin.PUT("/auth/password", adminAuthH.ChangePassword)
	admin.POST("/auth/refresh", adminAuthH.RefreshToken)
	admin.POST("/auth/logout", adminAuthH.Logout)
	admin.GET("/users", middleware.RequireRole("admin"), adminAuthH.ListUsers)
	admin.POST("/users", middleware.RequireRole("admin"), adminAuthH.CreateUser)
	admin.PUT("/users/:id", middleware.RequireRole("admin"), adminAuthH.UpdateUser)
	admin.DELETE("/users/:id", middleware.RequireRole("admin"), adminAuthH.DeleteUser)

	// Phase 5: Content Filter
	adminFilterH := handler.NewAdminContentFilterHandler(contentFilterRepo, filterSvc)
	admin.GET("/content-filters", adminFilterH.ListRules)
	admin.POST("/content-filters", adminFilterH.CreateRule)
	admin.PUT("/content-filters/:id", adminFilterH.UpdateRule)
	admin.DELETE("/content-filters/:id", adminFilterH.DeleteRule)

	// Phase 5: Webhook
	adminWebhookH := handler.NewAdminWebhookHandler(webhookConfigRepo)
	admin.GET("/webhooks", adminWebhookH.ListWebhooks)
	admin.POST("/webhooks", adminWebhookH.CreateWebhook)
	admin.PUT("/webhooks/:id", adminWebhookH.UpdateWebhook)
	admin.DELETE("/webhooks/:id", adminWebhookH.DeleteWebhook)

	// Phase 5: Audit Log
	adminAuditH := handler.NewAdminAuditHandler(auditLogRepo)
	admin.GET("/audit-logs", adminAuditH.ListAuditLogs)

	// Security S2: IP Rule Management
	if ipAccess != nil {
		adminIPH := handler.NewAdminIPRuleHandler(ipRuleRepo, ipAccess)
		admin.GET("/ip-rules", adminIPH.ListRules)
		admin.POST("/ip-rules", adminIPH.CreateRule)
		admin.PUT("/ip-rules/:id", adminIPH.UpdateRule)
		admin.DELETE("/ip-rules/:id", adminIPH.DeleteRule)
		admin.POST("/ip-rules/batch-import", adminIPH.BatchImport)
	}

	// Security S2: Prompt Guard Management
	if promptGuardSvc != nil {
		adminPGH := handler.NewAdminPromptGuardHandler(promptGuardRuleRepo, promptGuardLogRepo, promptGuardSvc)
		admin.GET("/prompt-guard/rules", adminPGH.ListRules)
		admin.POST("/prompt-guard/rules", adminPGH.CreateRule)
		admin.PUT("/prompt-guard/rules/:id", adminPGH.UpdateRule)
		admin.DELETE("/prompt-guard/rules/:id", adminPGH.DeleteRule)
		admin.GET("/prompt-guard/logs", adminPGH.ListLogs)
		admin.GET("/prompt-guard/stats", adminPGH.Stats)
	}

	// Phase 5: Cache Management
	adminCacheH := handler.NewAdminCacheHandler(cacheSvc)
	admin.GET("/cache/stats", adminCacheH.CacheStats)
	admin.DELETE("/cache", adminCacheH.PurgeCache)

	// Admin AI Chat Assistant
	adminAIChatH := handler.NewAdminAIChatHandler(engine, modelRepo, logger)
	admin.POST("/ai/chat", adminAIChatH.Chat)
	admin.GET("/ai/models", adminAIChatH.AvailableModels)

	logger.Info("admin API routes registered")

	// --- HTTP Server ---
	srv := &http.Server{
		Addr:         cfg.Server.Addr,
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	go func() {
		logger.Info("server starting", zap.String("addr", cfg.Server.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	// --- Graceful Shutdown ---
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutting down...")

	engine.StopHealthCheck()
	alertSvc.Stop()
	cacheSvc.Stop()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown", zap.Error(err))
	}
	sqlDB.Close()
	rdb.Close()
	logger.Info("server stopped")
}

func initLogger(level string) *zap.Logger {
	var lvl zapcore.Level
	switch level {
	case "debug":
		lvl = zapcore.DebugLevel
	case "warn":
		lvl = zapcore.WarnLevel
	case "error":
		lvl = zapcore.ErrorLevel
	default:
		lvl = zapcore.InfoLevel
	}

	cfg := zap.Config{
		Level:       zap.NewAtomicLevelAt(lvl),
		Development: lvl == zapcore.DebugLevel,
		Encoding:    "json",
		EncoderConfig: zapcore.EncoderConfig{
			TimeKey:        "ts",
			LevelKey:       "level",
			NameKey:        "logger",
			CallerKey:      "caller",
			MessageKey:     "msg",
			StacktraceKey:  "stacktrace",
			LineEnding:     zapcore.DefaultLineEnding,
			EncodeLevel:    zapcore.LowercaseLevelEncoder,
			EncodeTime:     zapcore.ISO8601TimeEncoder,
			EncodeDuration: zapcore.SecondsDurationEncoder,
			EncodeCaller:   zapcore.ShortCallerEncoder,
		},
		OutputPaths:      []string{"stdout"},
		ErrorOutputPaths: []string{"stderr"},
	}

	logger, err := cfg.Build()
	if err != nil {
		panic(err)
	}
	return logger
}

// registerProviders 从数据库加载 Provider 配置并注册到 Registry
func registerProviders(db *gorm.DB, reg *provider.Registry, logger *zap.Logger) {
	providerRepo := repo.NewProviderRepo(db)
	providers, err := providerRepo.ListActive()
	if err != nil {
		logger.Warn("load providers from DB", zap.Error(err))
		return
	}

	for _, p := range providers {
		type authCfg struct {
			ApiKey       string `json:"api_key"`
			OrgID        string `json:"org_id"`
			ResourceName string `json:"resource_name"`
			DeploymentID string `json:"deployment_id"`
			APIVersion   string `json:"api_version"`
			Region       string `json:"region"`
		}
		var auth authCfg
		if err := parseJSON(p.AuthConfig, &auth); err != nil {
			logger.Error("parse auth config", zap.String("id", p.ID), zap.Error(err))
			continue
		}

		var llm provider.LLMProvider

		switch {
		case p.OpenAICompat:
			// OpenAI 兼容协议的 Provider（OpenAI、DeepSeek 等）
			opts := []openai.Option{}
			if auth.OrgID != "" {
				opts = append(opts, openai.WithOrgID(auth.OrgID))
			}
			llm = openai.New(p.BaseURL, auth.ApiKey, opts...)

		case p.ID == "anthropic" || p.Name == "Anthropic":
			opts := []anthropic.Option{}
			if p.BaseURL != "" && p.BaseURL != "https://api.anthropic.com" {
				opts = append(opts, anthropic.WithBaseURL(p.BaseURL))
			}
			llm = anthropic.New(auth.ApiKey, opts...)

		case p.ID == "google" || p.Name == "Google":
			opts := []google.Option{}
			if p.BaseURL != "" && p.BaseURL != "https://generativelanguage.googleapis.com" {
				opts = append(opts, google.WithBaseURL(p.BaseURL))
			}
			llm = google.New(auth.ApiKey, opts...)

		case p.ID == "azure" || containsIgnoreCase(p.Name, "azure"):
			opts := []azure.Option{}
			if auth.ResourceName != "" {
				opts = append(opts, azure.WithResourceName(auth.ResourceName))
			}
			if auth.DeploymentID != "" {
				opts = append(opts, azure.WithDeploymentID(auth.DeploymentID))
			}
			if auth.APIVersion != "" {
				opts = append(opts, azure.WithAPIVersion(auth.APIVersion))
			}
			if p.BaseURL != "" {
				opts = append(opts, azure.WithBaseURL(p.BaseURL))
			}
			llm = azure.New(auth.ApiKey, opts...)

		case p.ID == "ollama" || containsIgnoreCase(p.Name, "ollama"):
			llm = ollama.New(p.BaseURL)

		default:
			logger.Warn("unsupported provider protocol, trying OpenAI-compat",
				zap.String("id", p.ID))
			llm = openai.New(p.BaseURL, auth.ApiKey)
		}

		reg.Register(p.ID, llm)
		reg.Register(p.Name, llm)
		logger.Info("registered provider",
			zap.String("id", p.ID),
			zap.String("name", p.Name),
			zap.String("type", fmt.Sprintf("%T", llm)))
	}
}

func containsIgnoreCase(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}

func parseJSON(s string, v any) error {
	return json.Unmarshal([]byte(s), v)
}
