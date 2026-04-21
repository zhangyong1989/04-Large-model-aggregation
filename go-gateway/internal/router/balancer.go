package router

import (
	"math/rand"
	"sync"
	"sync/atomic"
)

// Balancer 加权轮询负载均衡器
type Balancer struct {
	healthChecker *HealthChecker
	counter       atomic.Uint64
	mu            sync.RWMutex
}

func NewBalancer(hc *HealthChecker) *Balancer {
	return &Balancer{healthChecker: hc}
}

// Pick 从排序后的候选列表中按加权轮询选择一个
// 如果列表只有一个元素，直接返回
func (b *Balancer) Pick(scored []ScoredCandidate) *ScoredCandidate {
	if len(scored) == 0 {
		return nil
	}
	if len(scored) == 1 {
		return &scored[0]
	}

	// 计算有效权重（结合 Score 和限流余量）
	weights := make([]float64, len(scored))
	totalWeight := 0.0
	for i, sc := range scored {
		w := sc.Score
		if w <= 0 {
			w = 0.01
		}
		// 根据限流余量调整
		if b.healthChecker != nil {
			rlRate := b.healthChecker.RateLimitRate(sc.Provider.ID)
			w *= (1.0 - rlRate) // 限流比例越高，权重越低
		}
		weights[i] = w
		totalWeight += w
	}

	if totalWeight <= 0 {
		idx := b.counter.Add(1) % uint64(len(scored))
		return &scored[idx]
	}

	// 加权随机选择（比纯轮询更均匀）
	r := rand.Float64() * totalWeight
	cumulative := 0.0
	for i, w := range weights {
		cumulative += w
		if r <= cumulative {
			return &scored[i]
		}
	}
	return &scored[len(scored)-1]
}

// PickN 选择前 N 个候选（用于 fallback 链）
func (b *Balancer) PickN(scored []ScoredCandidate, n int) []ScoredCandidate {
	if n >= len(scored) {
		return scored
	}
	return scored[:n]
}
