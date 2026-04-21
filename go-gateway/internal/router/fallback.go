package router

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"

	"llm-gateway/internal/provider"
)

// FallbackConfig fallback 配置
type FallbackConfig struct {
	MaxRetries     int                 // 最大 fallback 次数
	Chains         map[string][]string // 模型→fallback 模型列表
	RetryableHTTP  []int               // 可重试的 HTTP 状态码
}

func DefaultFallbackConfig() *FallbackConfig {
	return &FallbackConfig{
		MaxRetries:    3,
		RetryableHTTP: []int{http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout, http.StatusTooManyRequests},
	}
}

// FallbackManager Fallback 链管理
type FallbackManager struct {
	cfg    *FallbackConfig
	logger *zap.Logger
}

func NewFallbackManager(cfg *FallbackConfig, logger *zap.Logger) *FallbackManager {
	if cfg == nil {
		cfg = DefaultFallbackConfig()
	}
	return &FallbackManager{cfg: cfg, logger: logger}
}

// FallbackResult fallback 执行结果
type FallbackResult struct {
	Response    *provider.ChatResponse
	StreamCh    <-chan provider.StreamEvent
	Route       *Route
	Attempts    int
	FinalErr    error
}

// ExecuteFunc 尝试调用一个 Provider 的函数签名
type ExecuteFunc func(ctx context.Context, llm provider.LLMProvider, route *Route) (*provider.ChatResponse, error)

// ExecuteStreamFunc 流式调用函数签名
type ExecuteStreamFunc func(ctx context.Context, llm provider.LLMProvider, route *Route) (<-chan provider.StreamEvent, error)

// Execute 带 fallback 的非流式调用
func (fm *FallbackManager) Execute(
	ctx context.Context,
	candidates []ScoredCandidate,
	registry *provider.Registry,
	fn ExecuteFunc,
) *FallbackResult {
	result := &FallbackResult{}
	maxAttempts := fm.cfg.MaxRetries + 1
	if maxAttempts > len(candidates) {
		maxAttempts = len(candidates)
	}

	for i := 0; i < maxAttempts; i++ {
		c := candidates[i]
		result.Attempts = i + 1

		route := &Route{
			ProviderName: c.Provider.ID,
			ModelID:      c.Model.ID,
		}

		llm, err := registry.Get(c.Provider.ID)
		if err != nil {
			llm, err = registry.Get(c.Provider.Name)
		}
		if err != nil {
			fm.logger.Warn("provider not in registry, skipping",
				zap.String("provider", c.Provider.ID))
			continue
		}

		resp, err := fn(ctx, llm, route)
		if err == nil {
			result.Response = resp
			result.Route = route
			return result
		}

		// 判断是否可重试
		if !fm.isRetryable(err) {
			fm.logger.Warn("non-retryable error, stopping fallback",
				zap.String("provider", c.Provider.ID),
				zap.String("model", c.Model.ID),
				zap.Error(err))
			result.FinalErr = err
			result.Route = route
			return result
		}

		fm.logger.Warn("provider failed, trying fallback",
			zap.String("provider", c.Provider.ID),
			zap.String("model", c.Model.ID),
			zap.Int("attempt", i+1),
			zap.Error(err))
		result.FinalErr = err
		result.Route = route
	}

	if result.FinalErr == nil {
		result.FinalErr = fmt.Errorf("all %d providers exhausted", result.Attempts)
	}
	return result
}

// ExecuteStream 带 fallback 的流式调用
func (fm *FallbackManager) ExecuteStream(
	ctx context.Context,
	candidates []ScoredCandidate,
	registry *provider.Registry,
	fn ExecuteStreamFunc,
) *FallbackResult {
	result := &FallbackResult{}
	maxAttempts := fm.cfg.MaxRetries + 1
	if maxAttempts > len(candidates) {
		maxAttempts = len(candidates)
	}

	for i := 0; i < maxAttempts; i++ {
		c := candidates[i]
		result.Attempts = i + 1

		route := &Route{
			ProviderName: c.Provider.ID,
			ModelID:      c.Model.ID,
		}

		llm, err := registry.Get(c.Provider.ID)
		if err != nil {
			llm, err = registry.Get(c.Provider.Name)
		}
		if err != nil {
			continue
		}

		ch, err := fn(ctx, llm, route)
		if err == nil {
			result.StreamCh = ch
			result.Route = route
			return result
		}

		if !fm.isRetryable(err) {
			result.FinalErr = err
			result.Route = route
			return result
		}

		fm.logger.Warn("stream provider failed, trying fallback",
			zap.String("provider", c.Provider.ID),
			zap.String("model", c.Model.ID),
			zap.Int("attempt", i+1),
			zap.Error(err))
		result.FinalErr = err
		result.Route = route
	}

	if result.FinalErr == nil {
		result.FinalErr = fmt.Errorf("all %d providers exhausted for stream", result.Attempts)
	}
	return result
}

// isRetryable 判断错误是否可重试
func (fm *FallbackManager) isRetryable(err error) bool {
	if err == nil {
		return false
	}
	errMsg := err.Error()

	// 内容安全审核拒绝 → 不重试
	if strings.Contains(errMsg, "content_policy") ||
		strings.Contains(errMsg, "content_filter") ||
		strings.Contains(errMsg, "moderation") {
		return false
	}

	// 认证错误 → 不重试
	if strings.Contains(errMsg, "status 401") || strings.Contains(errMsg, "status 403") {
		return false
	}

	// 参数错误 → 不重试
	if strings.Contains(errMsg, "status 400") && !strings.Contains(errMsg, "overloaded") {
		return false
	}

	// 超时 → 可重试
	if strings.Contains(errMsg, "timeout") || strings.Contains(errMsg, "deadline exceeded") {
		return true
	}

	// 可重试状态码
	for _, code := range fm.cfg.RetryableHTTP {
		if strings.Contains(errMsg, fmt.Sprintf("status %d", code)) {
			return true
		}
	}

	// 网络连接错误 → 可重试
	if strings.Contains(errMsg, "connection refused") ||
		strings.Contains(errMsg, "no such host") ||
		strings.Contains(errMsg, "EOF") {
		return true
	}

	// 默认可重试（保守策略）
	return true
}

// GetFallbackChain 获取模型的 fallback 链
func (fm *FallbackManager) GetFallbackChain(modelID string) []string {
	if fm.cfg.Chains == nil {
		return nil
	}
	return fm.cfg.Chains[modelID]
}

// WaitRetryAfter 解析 Retry-After 并等待（简化实现）
func WaitRetryAfter(ctx context.Context, d time.Duration) {
	if d <= 0 {
		d = time.Second
	}
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
