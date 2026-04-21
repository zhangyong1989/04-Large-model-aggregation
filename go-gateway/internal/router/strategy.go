package router

import (
	"math"
	"sort"

	"llm-gateway/internal/config"
	"llm-gateway/internal/provider"
)

// StrategyType 路由策略类型
type StrategyType string

const (
	StrategyCost     StrategyType = "cost"
	StrategyLatency  StrategyType = "latency"
	StrategyQuality  StrategyType = "quality"
	StrategyBalanced StrategyType = "balanced"
)

// ScoredCandidate 评分后的候选
type ScoredCandidate struct {
	Candidate
	Score float64
}

// Strategy 路由策略排序器
type Strategy struct {
	healthChecker *HealthChecker
	weights       config.StrategyWeights
}

func NewStrategy(hc *HealthChecker, weights config.StrategyWeights) *Strategy {
	return &Strategy{
		healthChecker: hc,
		weights:       weights,
	}
}

// Rank 按策略对候选进行排序，返回得分降序排列
func (s *Strategy) Rank(candidates []Candidate, strategyType StrategyType, req *provider.ChatRequest) []ScoredCandidate {
	scored := make([]ScoredCandidate, len(candidates))
	for i, c := range candidates {
		scored[i] = ScoredCandidate{
			Candidate: c,
			Score:     s.calcScore(c, strategyType, req),
		}
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	return scored
}

func (s *Strategy) calcScore(c Candidate, st StrategyType, req *provider.ChatRequest) float64 {
	switch st {
	case StrategyCost:
		return s.costScore(c, req)
	case StrategyLatency:
		return s.latencyScore(c)
	case StrategyQuality:
		return s.qualityScore(c)
	case StrategyBalanced:
		return s.balancedScore(c, req)
	default:
		return s.balancedScore(c, req)
	}
}

// costScore 成本优先：越便宜分数越高
func (s *Strategy) costScore(c Candidate, req *provider.ChatRequest) float64 {
	estimatedCost := s.estimateCost(c, req)
	if estimatedCost <= 0 {
		return 1.0
	}
	return 1.0 / (1.0 + estimatedCost)
}

// latencyScore 延迟优先：延迟越低分数越高
func (s *Strategy) latencyScore(c Candidate) float64 {
	if s.healthChecker == nil {
		return 0.5
	}
	avgLatency := s.healthChecker.AvgLatency(c.Provider.ID)
	if avgLatency <= 0 {
		return 0.5 // 无数据时给中等分
	}
	ms := float64(avgLatency.Milliseconds())
	return 1.0 / (1.0 + ms/1000.0)
}

// qualityScore 质量优先：质量分*可用性权重
func (s *Strategy) qualityScore(c Candidate) float64 {
	quality := c.Model.QualityScore
	if quality <= 0 {
		quality = 0.5
	}
	availWeight := 1.0
	if s.healthChecker != nil {
		availWeight = s.healthChecker.AvailabilityWeight(c.Provider.ID)
	}
	return quality * availWeight
}

// balancedScore 混合策略：加权综合评分
func (s *Strategy) balancedScore(c Candidate, req *provider.ChatRequest) float64 {
	w := s.weights
	if w.Quality == 0 && w.Cost == 0 && w.Latency == 0 && w.Avail == 0 {
		w = config.DefaultStrategyWeights()
	}

	qScore := s.qualityScore(c)
	cScore := s.costScore(c, req)
	lScore := s.latencyScore(c)

	aScore := 1.0
	if s.healthChecker != nil {
		aScore = s.healthChecker.SuccessRate(c.Provider.ID)
	}

	return w.Quality*qScore + w.Cost*cScore + w.Latency*lScore + w.Avail*aScore
}

// estimateCost 估算单次请求成本 (per 1K tokens)
func (s *Strategy) estimateCost(c Candidate, req *provider.ChatRequest) float64 {
	inputTokens := float64(estimateInputTokens(req))
	// 粗估输出 token：取 max_tokens 或默认 512
	outputTokens := 512.0
	if req.MaxTokens != nil {
		outputTokens = math.Min(float64(*req.MaxTokens), float64(c.Model.MaxOutput))
	}

	// 价格单位：per 1M tokens
	inputCost := (inputTokens / 1_000_000.0) * c.Model.InputPrice
	outputCost := (outputTokens / 1_000_000.0) * c.Model.OutputPrice
	return inputCost + outputCost
}
