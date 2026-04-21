package service

import (
	"encoding/json"
	"math/rand"
	"sync"
	"time"

	"go.uber.org/zap"

	"llm-gateway/internal/model"
	"llm-gateway/internal/repo"
)

// ABService A/B 实验服务
type ABService struct {
	expRepo    *repo.ABExperimentRepo
	resultRepo *repo.ABResultRepo
	logger     *zap.Logger

	mu         sync.RWMutex
	cache      []model.ABExperiment // 运行中实验缓存
	lastSync   time.Time
	syncInterval time.Duration
}

func NewABService(expRepo *repo.ABExperimentRepo, resultRepo *repo.ABResultRepo, logger *zap.Logger) *ABService {
	return &ABService{
		expRepo:      expRepo,
		resultRepo:   resultRepo,
		logger:       logger,
		syncInterval: 30 * time.Second,
	}
}

// MatchExperiment 根据请求模型和租户匹配实验，返回分配的变体模型
// 如果没有匹配的实验，返回空字符串
func (s *ABService) MatchExperiment(requestedModel string, tenantID int64) (experimentID int64, variantModel string) {
	s.refreshCacheIfNeeded()

	s.mu.RLock()
	defer s.mu.RUnlock()

	now := time.Now()
	for _, exp := range s.cache {
		// 检查时间范围
		if exp.StartAt != nil && now.Before(*exp.StartAt) {
			continue
		}
		if exp.EndAt != nil && now.After(*exp.EndAt) {
			continue
		}
		// 检查租户匹配
		if exp.TenantID != 0 && exp.TenantID != tenantID {
			continue
		}
		// 检查模型匹配
		if exp.ModelFilter != "" && exp.ModelFilter != requestedModel {
			continue
		}

		// 解析 variants: {"model_a": 50, "model_b": 50}
		variants := make(map[string]float64)
		if err := json.Unmarshal([]byte(exp.Variants), &variants); err != nil {
			s.logger.Warn("parse AB variants", zap.Int64("exp_id", exp.ID), zap.Error(err))
			continue
		}

		selected := s.selectVariant(variants)
		if selected != "" {
			return exp.ID, selected
		}
	}

	return 0, ""
}

// RecordResult 记录实验结果
func (s *ABService) RecordResult(experimentID int64, variantModel string, tokens int, cost float64, latencyMs int64, isError bool) {
	if err := s.resultRepo.Upsert(experimentID, variantModel, tokens, cost, latencyMs, isError); err != nil {
		s.logger.Error("record AB result", zap.Error(err))
	}
	if err := s.expRepo.IncrementRequests(experimentID); err != nil {
		s.logger.Error("increment AB requests", zap.Error(err))
	}
}

// selectVariant 按权重随机选择变体
func (s *ABService) selectVariant(variants map[string]float64) string {
	if len(variants) == 0 {
		return ""
	}

	var totalWeight float64
	for _, w := range variants {
		totalWeight += w
	}
	if totalWeight <= 0 {
		return ""
	}

	r := rand.Float64() * totalWeight
	var cumulative float64
	for model, weight := range variants {
		cumulative += weight
		if r <= cumulative {
			return model
		}
	}

	// 兜底返回第一个
	for model := range variants {
		return model
	}
	return ""
}

// refreshCacheIfNeeded 定时刷新运行中实验缓存
func (s *ABService) refreshCacheIfNeeded() {
	s.mu.RLock()
	needSync := time.Since(s.lastSync) > s.syncInterval
	s.mu.RUnlock()

	if !needSync {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// double-check
	if time.Since(s.lastSync) <= s.syncInterval {
		return
	}

	exps, err := s.expRepo.ListRunning()
	if err != nil {
		s.logger.Error("refresh AB cache", zap.Error(err))
		return
	}
	s.cache = exps
	s.lastSync = time.Now()
}
