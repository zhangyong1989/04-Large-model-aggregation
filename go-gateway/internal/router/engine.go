package router

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"llm-gateway/internal/config"
	"llm-gateway/internal/provider"
	"llm-gateway/internal/repo"
)

// Route 路由结果
type Route struct {
	ProviderName string
	ModelID      string
}

// Engine Phase 2 智能路由引擎：Pipeline 架构
// resolve → filter → strategy → balance → call → fallback
type Engine struct {
	resolver  *Resolver
	filter    *Filter
	strategy  *Strategy
	balancer  *Balancer
	fallback  *FallbackManager
	health    *HealthChecker
	registry  *provider.Registry
	logger    *zap.Logger

	defaultStrategy StrategyType
}

// EngineConfig 路由引擎构建参数
type EngineConfig struct {
	ModelRepo       *repo.ModelRepo
	ProviderRepo    *repo.ProviderRepo
	Registry        *provider.Registry
	Logger          *zap.Logger
	RouterCfg       *config.RouterConfigV2
}

func NewEngine(cfg *EngineConfig) *Engine {
	routerCfg := cfg.RouterCfg
	if routerCfg == nil {
		routerCfg = &config.RouterConfigV2{
			DefaultStrategy: "balanced",
			MaxFallbacks:    3,
			StrategyWeights: config.DefaultStrategyWeights(),
		}
	}

	// 初始化健康检查器
	hcCfg := DefaultHealthCheckConfig()
	if routerCfg.HealthCheck.DegradeOnFail > 0 {
		hcCfg.DegradeOnFail = routerCfg.HealthCheck.DegradeOnFail
	}
	if routerCfg.HealthCheck.RecoverOnOK > 0 {
		hcCfg.RecoverOnOK = routerCfg.HealthCheck.RecoverOnOK
	}
	healthChecker := NewHealthChecker(cfg.Registry, cfg.Logger, hcCfg)

	// Fallback 配置
	fbCfg := DefaultFallbackConfig()
	if routerCfg.MaxFallbacks > 0 {
		fbCfg.MaxRetries = routerCfg.MaxFallbacks
	}
	fbCfg.Chains = routerCfg.FallbackChains

	defaultStrategy := StrategyType(routerCfg.DefaultStrategy)
	if defaultStrategy == "" || defaultStrategy == "direct" {
		defaultStrategy = StrategyBalanced
	}

	return &Engine{
		resolver: NewResolver(cfg.ModelRepo, cfg.ProviderRepo,
			routerCfg.ModelAliases, routerCfg.EquivGroups),
		filter:          NewFilter(healthChecker),
		strategy:        NewStrategy(healthChecker, routerCfg.StrategyWeights),
		balancer:        NewBalancer(healthChecker),
		fallback:        NewFallbackManager(fbCfg, cfg.Logger),
		health:          healthChecker,
		registry:        cfg.Registry,
		logger:          cfg.Logger,
		defaultStrategy: defaultStrategy,
	}
}

// StartHealthCheck 启动后台健康检查
func (e *Engine) StartHealthCheck(ctx context.Context) {
	e.health.Start(ctx)
}

// StopHealthCheck 停止健康检查
func (e *Engine) StopHealthCheck() {
	e.health.Stop()
}

// HealthChecker 暴露健康检查器（供 service 层记录请求结果）
func (e *Engine) HealthChecker() *HealthChecker {
	return e.health
}

// RegisterProvider 注册供应商到健康检查器
func (e *Engine) RegisterProvider(providerID string) {
	e.health.RegisterProvider(providerID)
}

// Resolve Phase 1 兼容接口：直接返回单个路由
func (e *Engine) Resolve(modelID string) (*Route, provider.LLMProvider, error) {
	candidates, _, err := e.resolver.Resolve(modelID)
	if err != nil {
		return nil, nil, fmt.Errorf("model %q not found: %w", modelID, err)
	}

	if len(candidates) == 0 {
		return nil, nil, fmt.Errorf("no candidates for model %q", modelID)
	}

	c := candidates[0]
	llm, err := e.registry.Get(c.Provider.ID)
	if err != nil {
		llm, err = e.registry.Get(c.Provider.Name)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("provider %q not registered", c.Provider.Name)
	}

	return &Route{ProviderName: c.Provider.ID, ModelID: c.Model.ID}, llm, nil
}

// Route Phase 2 完整路由管线：返回排序后的候选列表
func (e *Engine) Route(req *provider.ChatRequest, tenantStrategy string) ([]ScoredCandidate, error) {
	// ① 模型解析
	candidates, aliasStrategy, err := e.resolver.Resolve(req.Model)
	if err != nil {
		return nil, err
	}

	// ② 能力筛选 + 可用性过滤
	filtered := e.filter.Apply(candidates, req)
	if len(filtered) == 0 {
		return nil, fmt.Errorf("no available provider for model %q after filtering", req.Model)
	}

	// ③ 确定策略（优先级：别名策略 > 租户策略 > 全局默认）
	st := e.defaultStrategy
	if tenantStrategy != "" {
		st = StrategyType(tenantStrategy)
	}
	if aliasStrategy != "" {
		st = StrategyType(aliasStrategy)
	}

	// ④ 策略排序
	scored := e.strategy.Rank(filtered, st, req)

	return scored, nil
}

// ExecuteWithFallback 带 fallback 的非流式调用
func (e *Engine) ExecuteWithFallback(
	ctx context.Context,
	req *provider.ChatRequest,
	tenantStrategy string,
) (*FallbackResult, error) {
	scored, err := e.Route(req, tenantStrategy)
	if err != nil {
		return nil, err
	}

	result := e.fallback.Execute(ctx, scored, e.registry,
		func(ctx context.Context, llm provider.LLMProvider, route *Route) (*provider.ChatResponse, error) {
			return llm.ChatCompletion(ctx, req)
		})

	return result, nil
}

// ExecuteStreamWithFallback 带 fallback 的流式调用
func (e *Engine) ExecuteStreamWithFallback(
	ctx context.Context,
	req *provider.ChatRequest,
	tenantStrategy string,
) (*FallbackResult, error) {
	scored, err := e.Route(req, tenantStrategy)
	if err != nil {
		return nil, err
	}

	result := e.fallback.ExecuteStream(ctx, scored, e.registry,
		func(ctx context.Context, llm provider.LLMProvider, route *Route) (<-chan provider.StreamEvent, error) {
			return llm.ChatCompletionStream(ctx, req)
		})

	return result, nil
}
