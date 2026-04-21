package router

import (
	"testing"
	"time"

	"go.uber.org/zap"

	"llm-gateway/internal/provider"
)

func TestHealthChecker_StateTransitions(t *testing.T) {
	logger := zap.NewNop()
	cfg := &HealthCheckConfig{
		Interval:       time.Hour, // 不自动探测
		WindowDuration: 5 * time.Minute,
		DegradeOnFail:  2,
		RecoverOnOK:    3,
		BaseCooldown:   100 * time.Millisecond,
		MaxCooldown:    time.Second,
		SuccessRateMin: 0.95,
		RateLimitMax:   0.30,
	}
	hc := NewHealthChecker(provider.NewRegistry(), logger, cfg)
	hc.RegisterProvider("test-provider")

	// 初始状态应该是 HEALTHY
	ph := hc.GetHealth("test-provider")
	if ph.State != HealthHealthy {
		t.Errorf("expected HEALTHY, got %s", ph.State)
	}

	// 连续2次失败 → DEGRADED
	hc.RecordFailure("test-provider")
	hc.RecordFailure("test-provider")
	ph = hc.GetHealth("test-provider")
	if ph.State != HealthDegraded {
		t.Errorf("expected DEGRADED after 2 failures, got %s", ph.State)
	}

	// 再次失败 → UNHEALTHY
	hc.RecordFailure("test-provider")
	ph = hc.GetHealth("test-provider")
	if ph.State != HealthUnhealthy {
		t.Errorf("expected UNHEALTHY after 3 failures, got %s", ph.State)
	}

	// UNHEALTHY 时不可用（在冷却期内）
	if hc.IsAvailable("test-provider") {
		t.Error("expected unavailable during cooldown")
	}

	// 等待冷却期过后
	time.Sleep(150 * time.Millisecond)
	if !hc.IsAvailable("test-provider") {
		t.Error("expected available after cooldown")
	}

	// 连续3次成功 → HEALTHY
	hc.RecordSuccess("test-provider", 10*time.Millisecond)
	hc.RecordSuccess("test-provider", 10*time.Millisecond)
	hc.RecordSuccess("test-provider", 10*time.Millisecond)
	ph = hc.GetHealth("test-provider")
	if ph.State != HealthHealthy {
		t.Errorf("expected HEALTHY after 3 successes, got %s", ph.State)
	}
}

func TestHealthChecker_SuccessRate(t *testing.T) {
	logger := zap.NewNop()
	hc := NewHealthChecker(provider.NewRegistry(), logger, DefaultHealthCheckConfig())
	hc.RegisterProvider("p1")

	// 记录10次成功，2次失败
	for i := 0; i < 10; i++ {
		hc.RecordSuccess("p1", 50*time.Millisecond)
	}
	hc.RecordFailure("p1")
	hc.RecordFailure("p1")

	rate := hc.SuccessRate("p1")
	// 10/12 ≈ 0.833
	if rate < 0.83 || rate > 0.84 {
		t.Errorf("expected success rate ~0.833, got %.3f", rate)
	}
}

func TestHealthChecker_AvgLatency(t *testing.T) {
	logger := zap.NewNop()
	hc := NewHealthChecker(provider.NewRegistry(), logger, DefaultHealthCheckConfig())
	hc.RegisterProvider("p1")

	hc.RecordSuccess("p1", 100*time.Millisecond)
	hc.RecordSuccess("p1", 200*time.Millisecond)

	avg := hc.AvgLatency("p1")
	expected := 150 * time.Millisecond
	if avg < expected-10*time.Millisecond || avg > expected+10*time.Millisecond {
		t.Errorf("expected avg latency ~150ms, got %v", avg)
	}
}

func TestHealthChecker_AvailabilityWeight(t *testing.T) {
	logger := zap.NewNop()
	cfg := &HealthCheckConfig{
		Interval:       time.Hour,
		WindowDuration: 5 * time.Minute,
		DegradeOnFail:  1, // 1次失败即降级
		RecoverOnOK:    1,
		BaseCooldown:   time.Millisecond,
		MaxCooldown:    time.Millisecond,
	}
	hc := NewHealthChecker(provider.NewRegistry(), logger, cfg)
	hc.RegisterProvider("p1")

	if w := hc.AvailabilityWeight("p1"); w != 1.0 {
		t.Errorf("HEALTHY weight should be 1.0, got %f", w)
	}

	hc.RecordFailure("p1")
	if w := hc.AvailabilityWeight("p1"); w != 0.5 {
		t.Errorf("DEGRADED weight should be 0.5, got %f", w)
	}

	hc.RecordFailure("p1")
	if w := hc.AvailabilityWeight("p1"); w != 0.1 {
		t.Errorf("UNHEALTHY weight should be 0.1, got %f", w)
	}
}
