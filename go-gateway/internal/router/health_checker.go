package router

import (
	"context"
	"math"
	"sync"
	"time"

	"go.uber.org/zap"

	"llm-gateway/internal/provider"
)

// HealthState 供应商健康状态
type HealthState string

const (
	HealthHealthy   HealthState = "healthy"
	HealthDegraded  HealthState = "degraded"
	HealthUnhealthy HealthState = "unhealthy"
)

// ProviderHealth 单个供应商的健康数据
type ProviderHealth struct {
	mu sync.RWMutex

	ProviderID string
	State      HealthState

	// 滑动窗口统计
	successCount int
	failCount    int
	rateLimited  int // 429 次数
	totalLatency time.Duration
	requestCount int

	// 状态机参数
	consecutiveSuccess int
	consecutiveFail    int
	cooldownUntil      time.Time
	cooldownMultiplier int

	// 最近一次检测
	lastCheck time.Time
	lastP99   time.Duration
}

// HealthChecker 供应商健康检查器
type HealthChecker struct {
	mu        sync.RWMutex
	providers map[string]*ProviderHealth
	registry  *provider.Registry
	logger    *zap.Logger
	cfg       *HealthCheckConfig

	cancel context.CancelFunc
}

type HealthCheckConfig struct {
	Interval       time.Duration // 健康探测间隔
	WindowDuration time.Duration // 滑动窗口时长
	DegradeOnFail  int           // 连续失败N次→DEGRADED
	RecoverOnOK    int           // 连续成功N次→HEALTHY
	BaseCooldown   time.Duration // 基础冷却时间
	MaxCooldown    time.Duration // 最大冷却时间
	SuccessRateMin float64       // 成功率阈值 (低于此值→DEGRADED)
	RateLimitMax   float64       // 429 比例阈值 (高于此值→降权)
}

func DefaultHealthCheckConfig() *HealthCheckConfig {
	return &HealthCheckConfig{
		Interval:       30 * time.Second,
		WindowDuration: 5 * time.Minute,
		DegradeOnFail:  2,
		RecoverOnOK:    3,
		BaseCooldown:   10 * time.Second,
		MaxCooldown:    5 * time.Minute,
		SuccessRateMin: 0.95,
		RateLimitMax:   0.30,
	}
}

func NewHealthChecker(registry *provider.Registry, logger *zap.Logger, cfg *HealthCheckConfig) *HealthChecker {
	if cfg == nil {
		cfg = DefaultHealthCheckConfig()
	}
	return &HealthChecker{
		providers: make(map[string]*ProviderHealth),
		registry:  registry,
		logger:    logger,
		cfg:       cfg,
	}
}

// RegisterProvider 注册供应商到健康检查器
func (hc *HealthChecker) RegisterProvider(providerID string) {
	hc.mu.Lock()
	defer hc.mu.Unlock()
	if _, exists := hc.providers[providerID]; !exists {
		hc.providers[providerID] = &ProviderHealth{
			ProviderID:         providerID,
			State:              HealthHealthy,
			cooldownMultiplier: 1,
		}
	}
}

// Start 启动后台健康检查
func (hc *HealthChecker) Start(ctx context.Context) {
	ctx, hc.cancel = context.WithCancel(ctx)
	go hc.loop(ctx)
}

// Stop 停止健康检查
func (hc *HealthChecker) Stop() {
	if hc.cancel != nil {
		hc.cancel()
	}
}

func (hc *HealthChecker) loop(ctx context.Context) {
	ticker := time.NewTicker(hc.cfg.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			hc.probeAll(ctx)
		}
	}
}

func (hc *HealthChecker) probeAll(ctx context.Context) {
	hc.mu.RLock()
	ids := make([]string, 0, len(hc.providers))
	for id := range hc.providers {
		ids = append(ids, id)
	}
	hc.mu.RUnlock()

	for _, id := range ids {
		llm, err := hc.registry.Get(id)
		if err != nil {
			continue
		}
		probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		start := time.Now()
		probeErr := llm.HealthCheck(probeCtx)
		latency := time.Since(start)
		cancel()

		if probeErr != nil {
			hc.RecordFailure(id)
			hc.logger.Warn("health probe failed",
				zap.String("provider", id),
				zap.Error(probeErr),
				zap.Duration("latency", latency))
		} else {
			hc.RecordSuccess(id, latency)
		}
	}
}

// RecordSuccess 记录一次成功请求
func (hc *HealthChecker) RecordSuccess(providerID string, latency time.Duration) {
	ph := hc.getOrCreate(providerID)
	ph.mu.Lock()
	defer ph.mu.Unlock()

	ph.successCount++
	ph.requestCount++
	ph.totalLatency += latency
	ph.consecutiveSuccess++
	ph.consecutiveFail = 0
	ph.lastCheck = time.Now()

	// 状态转换：DEGRADED/UNHEALTHY → 连续成功达标 → HEALTHY
	if ph.State != HealthHealthy && ph.consecutiveSuccess >= hc.cfg.RecoverOnOK {
		ph.State = HealthHealthy
		ph.cooldownMultiplier = 1
		hc.logger.Info("provider recovered", zap.String("provider", providerID))
	}
}

// RecordFailure 记录一次失败请求
func (hc *HealthChecker) RecordFailure(providerID string) {
	ph := hc.getOrCreate(providerID)
	ph.mu.Lock()
	defer ph.mu.Unlock()

	ph.failCount++
	ph.requestCount++
	ph.consecutiveFail++
	ph.consecutiveSuccess = 0
	ph.lastCheck = time.Now()

	switch ph.State {
	case HealthHealthy:
		if ph.consecutiveFail >= hc.cfg.DegradeOnFail {
			ph.State = HealthDegraded
			hc.logger.Warn("provider degraded", zap.String("provider", providerID))
		}
	case HealthDegraded:
		ph.State = HealthUnhealthy
		cooldown := time.Duration(ph.cooldownMultiplier) * hc.cfg.BaseCooldown
		if cooldown > hc.cfg.MaxCooldown {
			cooldown = hc.cfg.MaxCooldown
		}
		ph.cooldownUntil = time.Now().Add(cooldown)
		ph.cooldownMultiplier = int(math.Min(float64(ph.cooldownMultiplier*2), 16))
		hc.logger.Error("provider unhealthy",
			zap.String("provider", providerID),
			zap.Duration("cooldown", cooldown))
	}
}

// RecordRateLimit 记录一次 429 限流
func (hc *HealthChecker) RecordRateLimit(providerID string) {
	ph := hc.getOrCreate(providerID)
	ph.mu.Lock()
	defer ph.mu.Unlock()

	ph.rateLimited++
	ph.requestCount++
	ph.lastCheck = time.Now()
}

// GetHealth 获取供应商健康状态
func (hc *HealthChecker) GetHealth(providerID string) *ProviderHealth {
	hc.mu.RLock()
	ph, ok := hc.providers[providerID]
	hc.mu.RUnlock()
	if !ok {
		return &ProviderHealth{ProviderID: providerID, State: HealthHealthy}
	}
	return ph
}

// IsAvailable 判断供应商是否可用
func (hc *HealthChecker) IsAvailable(providerID string) bool {
	ph := hc.GetHealth(providerID)
	ph.mu.RLock()
	defer ph.mu.RUnlock()

	if ph.State == HealthUnhealthy {
		return time.Now().After(ph.cooldownUntil)
	}
	return true
}

// SuccessRate 返回供应商成功率 (0~1)
func (hc *HealthChecker) SuccessRate(providerID string) float64 {
	ph := hc.GetHealth(providerID)
	ph.mu.RLock()
	defer ph.mu.RUnlock()

	if ph.requestCount == 0 {
		return 1.0
	}
	return float64(ph.successCount) / float64(ph.requestCount)
}

// RateLimitRate 返回 429 比例
func (hc *HealthChecker) RateLimitRate(providerID string) float64 {
	ph := hc.GetHealth(providerID)
	ph.mu.RLock()
	defer ph.mu.RUnlock()

	if ph.requestCount == 0 {
		return 0.0
	}
	return float64(ph.rateLimited) / float64(ph.requestCount)
}

// AvgLatency 返回平均延迟
func (hc *HealthChecker) AvgLatency(providerID string) time.Duration {
	ph := hc.GetHealth(providerID)
	ph.mu.RLock()
	defer ph.mu.RUnlock()

	if ph.successCount == 0 {
		return 0
	}
	return ph.totalLatency / time.Duration(ph.successCount)
}

// AvailabilityWeight 可用性权重（HEALTHY=1.0, DEGRADED=0.5, UNHEALTHY=0.1）
func (hc *HealthChecker) AvailabilityWeight(providerID string) float64 {
	ph := hc.GetHealth(providerID)
	ph.mu.RLock()
	defer ph.mu.RUnlock()

	switch ph.State {
	case HealthHealthy:
		return 1.0
	case HealthDegraded:
		return 0.5
	default:
		return 0.1
	}
}

// ResetWindow 重置滑动窗口统计（由定时器周期调用）
func (hc *HealthChecker) ResetWindow() {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	for _, ph := range hc.providers {
		ph.mu.Lock()
		ph.successCount = 0
		ph.failCount = 0
		ph.rateLimited = 0
		ph.totalLatency = 0
		ph.requestCount = 0
		ph.mu.Unlock()
	}
}

func (hc *HealthChecker) getOrCreate(providerID string) *ProviderHealth {
	hc.mu.RLock()
	ph, ok := hc.providers[providerID]
	hc.mu.RUnlock()
	if ok {
		return ph
	}

	hc.mu.Lock()
	defer hc.mu.Unlock()
	if ph, ok = hc.providers[providerID]; ok {
		return ph
	}
	ph = &ProviderHealth{
		ProviderID:         providerID,
		State:              HealthHealthy,
		cooldownMultiplier: 1,
	}
	hc.providers[providerID] = ph
	return ph
}
