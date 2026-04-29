package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"go.uber.org/zap"

	"llm-gateway/internal/middleware"
	"llm-gateway/internal/model"
	"llm-gateway/internal/provider"
	"llm-gateway/internal/repo"
	"llm-gateway/internal/router"
)

type ChatService struct {
	engine         *router.Engine
	logRepo        *repo.LogRepo
	budgetSvc      *BudgetService
	billingSvc     *BillingService
	alertSvc       *AlertService
	abSvc          *ABService
	cacheSvc       *SemanticCacheService
	filterSvc      *ContentFilterService
	webhookSvc     *WebhookService
	promptGuardSvc *PromptGuardService
	logger         *zap.Logger
}

func NewChatService(engine *router.Engine, logRepo *repo.LogRepo, budgetSvc *BudgetService, billingSvc *BillingService, alertSvc *AlertService, abSvc *ABService, cacheSvc *SemanticCacheService, filterSvc *ContentFilterService, webhookSvc *WebhookService, logger *zap.Logger) *ChatService {
	return &ChatService{
		engine:     engine,
		logRepo:    logRepo,
		budgetSvc:  budgetSvc,
		billingSvc: billingSvc,
		alertSvc:   alertSvc,
		abSvc:      abSvc,
		cacheSvc:   cacheSvc,
		filterSvc:  filterSvc,
		webhookSvc: webhookSvc,
		logger:     logger,
	}
}

// SetPromptGuard 设置 Prompt 注入检测服务（可选）
func (s *ChatService) SetPromptGuard(svc *PromptGuardService) {
	s.promptGuardSvc = svc
}

// ChatCompletion Phase 3 非流式调用：预算检查 + 智能路由 + Fallback + 计费
func (s *ChatService) ChatCompletion(ctx context.Context, req *provider.ChatRequest, tenantID int64, apiKeyID int64, clientIP, userAgent string) (*provider.ChatResponse, error) {
	tenantStrategy := middleware.GetTenantStrategy(ctx)

	// Security S2: Prompt 注入检测（在内容过滤之前）
	if s.promptGuardSvc != nil {
		result := s.promptGuardSvc.Check(req.Messages, tenantID, apiKeyID, clientIP)
		if result.Action == "block" {
			return nil, fmt.Errorf("request blocked: prompt injection detected (score: %d)", result.MaxScore)
		}
		if result.Action == "defend" {
			hasSystem := false
			for i, m := range req.Messages {
				if m.Role == "system" {
					if s, ok := m.Content.(string); ok {
						req.Messages[i].Content = s + "\n\n" + result.DefendPrompt
					}
					hasSystem = true
					break
				}
			}
			if !hasSystem {
				req.Messages = append([]provider.Message{{Role: "system", Content: result.DefendPrompt}}, req.Messages...)
			}
		}
	}

	// Phase 5: 内容安全过滤
	if s.filterSvc != nil {
		result := s.filterSvc.Check(req.Messages)
		if result.Blocked {
			return nil, fmt.Errorf("content blocked by safety filter")
		}
	}

	// Phase 5: 语义缓存查询
	if s.cacheSvc != nil {
		if cached, hit := s.cacheSvc.Get(ctx, req.Model, req.Messages); hit {
			return cached, nil
		}
	}

	// Phase 4: A/B 实验流量分配
	var abExpID int64
	var abVariant string
	if s.abSvc != nil {
		abExpID, abVariant = s.abSvc.MatchExperiment(req.Model, tenantID)
		if abVariant != "" {
			s.logger.Debug("AB experiment matched",
				zap.Int64("exp_id", abExpID),
				zap.String("original_model", req.Model),
				zap.String("variant_model", abVariant))
			req.Model = abVariant
		}
	}

	start := time.Now()
	fbResult, err := s.engine.ExecuteWithFallback(ctx, req, tenantStrategy)
	latency := time.Since(start).Milliseconds()

	if err != nil {
		log := s.buildBaseLog(tenantID, apiKeyID, req.Model, false, int(latency), clientIP, userAgent)
		log.StatusCode = 503
		log.ErrorType = "no_provider"
		s.logRepo.AsyncCreate(log)
		return nil, err
	}

	log := s.buildBaseLog(tenantID, apiKeyID, req.Model, false, int(latency), clientIP, userAgent)

	if fbResult.Route != nil {
		log.ProviderID = fbResult.Route.ProviderName
		log.ModelActual = fbResult.Route.ModelID
	}
	if fbResult.Attempts > 1 {
		log.IsFallback = true
		log.FallbackFrom = req.Model
	}

	if fbResult.FinalErr != nil {
		log.StatusCode = 502
		log.ErrorType = "provider_error"
		s.logRepo.AsyncCreate(log)
		if fbResult.Route != nil {
			s.engine.HealthChecker().RecordFailure(fbResult.Route.ProviderName)
		}
		return nil, fbResult.FinalErr
	}

	log.StatusCode = 200
	if fbResult.Response != nil {
		log.InputTokens = fbResult.Response.Usage.PromptTokens
		log.OutputTokens = fbResult.Response.Usage.CompletionTokens
		log.TotalTokens = fbResult.Response.Usage.TotalTokens

		// Phase 3: 费用计算
		actualModel := log.ModelActual
		if actualModel == "" {
			actualModel = req.Model
		}
		costResult := s.billingSvc.CalculateCost(actualModel, log.InputTokens, log.OutputTokens)
		log.Cost = costResult.Cost
		log.Revenue = costResult.Revenue

		// 异步: Redis 预算累加 + 月度账单汇总
		s.budgetSvc.PostRecord(ctx, tenantID, costResult.Cost)
		s.billingSvc.AsyncRecordBilling(tenantID, log.ProviderID, actualModel,
			log.InputTokens, log.OutputTokens, costResult.Cost, costResult.Revenue)

		// Phase 4: 单次请求成本告警
		if s.alertSvc != nil && costResult.Cost > 0 {
			go s.alertSvc.CheckPerRequestCost(costResult.Cost, actualModel, log.ProviderID, tenantID)
		}

		// Phase 4: A/B 实验结果记录
		if s.abSvc != nil && abExpID > 0 {
			go s.abSvc.RecordResult(abExpID, abVariant,
				log.TotalTokens, costResult.Cost, int64(latency), false)
		}
	}
	s.logRepo.AsyncCreate(log)
	s.recordMetrics(log)

	if fbResult.Route != nil {
		s.engine.HealthChecker().RecordSuccess(
			fbResult.Route.ProviderName,
			time.Duration(latency)*time.Millisecond,
		)
	}

	if fbResult.Attempts > 1 {
		s.logger.Info("request used fallback",
			zap.String("model_requested", req.Model),
			zap.String("model_actual", fbResult.Route.ModelID),
			zap.String("provider", fbResult.Route.ProviderName),
			zap.Int("attempts", fbResult.Attempts))
	}

	// Phase 5: 写入语义缓存
	if s.cacheSvc != nil && fbResult.Response != nil {
		go s.cacheSvc.Put(ctx, req.Model, req.Messages, fbResult.Response)
	}

	return fbResult.Response, nil
}

// ChatCompletionStream Phase 3 流式调用：预算检查 + 智能路由 + Fallback + 计费
func (s *ChatService) ChatCompletionStream(ctx context.Context, req *provider.ChatRequest, tenantID int64, apiKeyID int64, clientIP, userAgent string) (<-chan provider.StreamEvent, error) {
	tenantStrategy := middleware.GetTenantStrategy(ctx)

	// Security S2: Prompt 注入检测（流式）
	if s.promptGuardSvc != nil {
		result := s.promptGuardSvc.Check(req.Messages, tenantID, apiKeyID, clientIP)
		if result.Action == "block" {
			return nil, fmt.Errorf("request blocked: prompt injection detected (score: %d)", result.MaxScore)
		}
		if result.Action == "defend" {
			hasSystem := false
			for i, m := range req.Messages {
				if m.Role == "system" {
					if cs, ok := m.Content.(string); ok {
						req.Messages[i].Content = cs + "\n\n" + result.DefendPrompt
					}
					hasSystem = true
					break
				}
			}
			if !hasSystem {
				req.Messages = append([]provider.Message{{Role: "system", Content: result.DefendPrompt}}, req.Messages...)
			}
		}
	}

	// Phase 4: A/B 实验流量分配
	var abExpID int64
	var abVariant string
	if s.abSvc != nil {
		abExpID, abVariant = s.abSvc.MatchExperiment(req.Model, tenantID)
		if abVariant != "" {
			req.Model = abVariant
		}
	}

	start := time.Now()
	fbResult, err := s.engine.ExecuteStreamWithFallback(ctx, req, tenantStrategy)
	if err != nil {
		log := s.buildBaseLog(tenantID, apiKeyID, req.Model, true, int(time.Since(start).Milliseconds()), clientIP, userAgent)
		log.StatusCode = 503
		log.ErrorType = "no_provider"
		s.logRepo.AsyncCreate(log)
		return nil, err
	}

	if fbResult.FinalErr != nil {
		if fbResult.Route != nil {
			s.engine.HealthChecker().RecordFailure(fbResult.Route.ProviderName)
		}
		return nil, fbResult.FinalErr
	}

	out := make(chan provider.StreamEvent, 32)
	go func() {
		defer close(out)
		var totalUsage provider.Usage
		for evt := range fbResult.StreamCh {
			out <- evt

			if evt.Err != nil {
				log := s.buildBaseLog(tenantID, apiKeyID, req.Model, true, int(time.Since(start).Milliseconds()), clientIP, userAgent)
				if fbResult.Route != nil {
					log.ProviderID = fbResult.Route.ProviderName
					log.ModelActual = fbResult.Route.ModelID
				}
				log.StatusCode = 502
				log.ErrorType = "stream_error"
				s.logRepo.AsyncCreate(log)
				if fbResult.Route != nil {
					s.engine.HealthChecker().RecordFailure(fbResult.Route.ProviderName)
				}
				return
			}
			if evt.Chunk != nil && evt.Chunk.Usage != nil {
				totalUsage = *evt.Chunk.Usage
			}
		}

		latency := int(time.Since(start).Milliseconds())
		log := s.buildBaseLog(tenantID, apiKeyID, req.Model, true, latency, clientIP, userAgent)
		if fbResult.Route != nil {
			log.ProviderID = fbResult.Route.ProviderName
			log.ModelActual = fbResult.Route.ModelID
		}
		if fbResult.Attempts > 1 {
			log.IsFallback = true
			log.FallbackFrom = req.Model
		}
		log.StatusCode = 200
		log.InputTokens = totalUsage.PromptTokens
		log.OutputTokens = totalUsage.CompletionTokens
		log.TotalTokens = totalUsage.TotalTokens

		// Phase 3: 费用计算
		actualModel := log.ModelActual
		if actualModel == "" {
			actualModel = req.Model
		}
		costResult := s.billingSvc.CalculateCost(actualModel, log.InputTokens, log.OutputTokens)
		log.Cost = costResult.Cost
		log.Revenue = costResult.Revenue

		s.budgetSvc.PostRecord(ctx, tenantID, costResult.Cost)
		s.billingSvc.AsyncRecordBilling(tenantID, log.ProviderID, actualModel,
			log.InputTokens, log.OutputTokens, costResult.Cost, costResult.Revenue)

		// Phase 4: 单次请求成本告警
		if s.alertSvc != nil && costResult.Cost > 0 {
			go s.alertSvc.CheckPerRequestCost(costResult.Cost, actualModel, log.ProviderID, tenantID)
		}

		// Phase 4: A/B 实验结果记录
		if s.abSvc != nil && abExpID > 0 {
			go s.abSvc.RecordResult(abExpID, abVariant,
				log.TotalTokens, costResult.Cost, int64(latency), false)
		}

		s.logRepo.AsyncCreate(log)
		s.recordMetrics(log)

		if fbResult.Route != nil {
			s.engine.HealthChecker().RecordSuccess(
				fbResult.Route.ProviderName,
				time.Duration(latency)*time.Millisecond,
			)
		}

		if fbResult.Attempts > 1 {
			s.logger.Info("stream request used fallback",
				zap.String("model_requested", req.Model),
				zap.String("provider", fbResult.Route.ProviderName),
				zap.Int("attempts", fbResult.Attempts))
		}
	}()

	return out, nil
}

func (s *ChatService) buildBaseLog(tenantID, apiKeyID int64, modelRequested string, isStream bool, latencyMs int, clientIP, userAgent string) *model.RequestLog {
	log := model.NewRequestLog()
	log.TenantID = tenantID
	log.ApiKeyID = apiKeyID
	log.ModelRequested = modelRequested
	log.IsStream = isStream
	log.TotalLatencyMs = latencyMs
	log.ClientIP = clientIP
	log.UserAgent = userAgent
	return log
}

// recordMetrics 向 Prometheus 报告业务指标
func (s *ChatService) recordMetrics(log *model.RequestLog) {
	modelID := log.ModelActual
	providerID := log.ProviderID

	if log.InputTokens > 0 {
		middleware.LLMTokensTotal.WithLabelValues(modelID, providerID, "input").Add(float64(log.InputTokens))
	}
	if log.OutputTokens > 0 {
		middleware.LLMTokensTotal.WithLabelValues(modelID, providerID, "output").Add(float64(log.OutputTokens))
	}
	if log.Cost > 0 {
		middleware.LLMRequestCostTotal.WithLabelValues(modelID, providerID).Add(log.Cost)
	}
	if log.Revenue > 0 {
		middleware.LLMRequestRevenueTotal.WithLabelValues(modelID, providerID).Add(log.Revenue)
	}
	if log.TotalLatencyMs > 0 {
		middleware.LLMRequestLatency.WithLabelValues(modelID, providerID).Observe(float64(log.TotalLatencyMs) / 1000.0)
	}
	if log.IsFallback {
		middleware.LLMFallbackTotal.WithLabelValues(log.FallbackFrom, modelID).Inc()
	}
	if log.StatusCode >= 500 || log.StatusCode == 502 {
		errType := log.ErrorType
		if errType == "" {
			errType = "status_" + strconv.Itoa(log.StatusCode)
		}
		middleware.LLMProviderErrors.WithLabelValues(providerID, errType).Inc()
	}
}
