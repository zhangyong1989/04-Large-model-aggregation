package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	"llm-gateway/internal/config"
	"llm-gateway/internal/model"
	"llm-gateway/internal/provider"
	"llm-gateway/internal/repo"
)

// SemanticCacheService 语义缓存服务
type SemanticCacheService struct {
	cacheRepo *repo.SemanticCacheRepo
	cfg       config.SemanticCacheConfig
	logger    *zap.Logger

	mu            sync.RWMutex
	cleanerCancel context.CancelFunc
}

func NewSemanticCacheService(cacheRepo *repo.SemanticCacheRepo, cfg config.SemanticCacheConfig, logger *zap.Logger) *SemanticCacheService {
	return &SemanticCacheService{
		cacheRepo: cacheRepo,
		cfg:       cfg,
		logger:    logger,
	}
}

// Start 启动过期清理 goroutine
func (s *SemanticCacheService) Start(ctx context.Context) {
	cleanCtx, cancel := context.WithCancel(ctx)
	s.cleanerCancel = cancel

	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-cleanCtx.Done():
				return
			case <-ticker.C:
				if deleted, err := s.cacheRepo.CleanExpired(); err != nil {
					s.logger.Error("clean expired cache", zap.Error(err))
				} else if deleted > 0 {
					s.logger.Info("cleaned expired cache entries", zap.Int64("deleted", deleted))
				}
			}
		}
	}()
}

// Stop 停止
func (s *SemanticCacheService) Stop() {
	if s.cleanerCancel != nil {
		s.cleanerCancel()
	}
}

// Get 查询缓存: 先精确 hash 匹配，再向量相似度搜索
func (s *SemanticCacheService) Get(ctx context.Context, modelID string, messages []provider.Message) (*provider.ChatResponse, bool) {
	if !s.cfg.Enabled {
		return nil, false
	}

	promptText := normalizePrompt(messages)
	promptHash := hashPrompt(promptText)

	// 1. 精确 hash 匹配
	entry, err := s.cacheRepo.FindByHash(modelID, promptHash)
	if err == nil && entry != nil {
		resp := s.deserializeResponse(entry.ResponseBody)
		if resp != nil {
			go s.cacheRepo.IncrementHitCount(entry.ID)
			s.logger.Debug("semantic cache hit (exact)",
				zap.String("model", modelID),
				zap.Int64("cache_id", entry.ID))
			return resp, true
		}
	}

	// 2. 向量相似度搜索 (需要 embedding，当前使用 hash 降级)
	// 完整实现需要调用 Embedding API，这里预留接口
	// 在有 Embedding 服务时，可以在此进行向量搜索

	return nil, false
}

// Put 写入缓存
func (s *SemanticCacheService) Put(ctx context.Context, modelID string, messages []provider.Message, resp *provider.ChatResponse) {
	if !s.cfg.Enabled {
		return
	}

	promptText := normalizePrompt(messages)
	promptHash := hashPrompt(promptText)

	respBody, err := json.Marshal(resp)
	if err != nil {
		s.logger.Error("marshal cache response", zap.Error(err))
		return
	}

	tokenCount := 0
	if resp.Usage.TotalTokens > 0 {
		tokenCount = resp.Usage.TotalTokens
	}

	ttlSec := s.cfg.TTLSeconds
	if ttlSec <= 0 {
		ttlSec = 3600 // 默认 1 小时
	}

	entry := &model.SemanticCache{
		Model:        modelID,
		PromptHash:   promptHash,
		PromptText:   promptText,
		ResponseBody: string(respBody),
		TokenCount:   tokenCount,
		TTLExpiresAt: repo.SetCacheTTL(ttlSec),
	}

	// 使用零向量占位 (完整实现需调用 Embedding API)
	embedding := make([]float32, 1536)

	if err := s.cacheRepo.Create(entry, embedding); err != nil {
		// 重复 hash 时忽略
		if !strings.Contains(err.Error(), "duplicate") {
			s.logger.Error("create cache entry", zap.Error(err))
		}
	}
}

// Stats 缓存统计
func (s *SemanticCacheService) Stats() (total int64, totalHits int64) {
	total, totalHits, _ = s.cacheRepo.Stats()
	return
}

// Purge 清空缓存
func (s *SemanticCacheService) Purge() error {
	return s.cacheRepo.Purge()
}

// normalizePrompt 将消息列表规范化为可比较字符串
func normalizePrompt(messages []provider.Message) string {
	var parts []string
	for _, m := range messages {
		var content string
		switch c := m.Content.(type) {
		case string:
			content = c
		default:
			b, _ := json.Marshal(c)
			content = string(b)
		}
		parts = append(parts, fmt.Sprintf("%s:%s", m.Role, content))
	}
	return strings.Join(parts, "\n")
}

// hashPrompt SHA256 hash
func hashPrompt(prompt string) string {
	h := sha256.Sum256([]byte(prompt))
	return fmt.Sprintf("%x", h)
}

// deserializeResponse 反序列化缓存的响应
func (s *SemanticCacheService) deserializeResponse(body string) *provider.ChatResponse {
	var resp provider.ChatResponse
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		s.logger.Error("deserialize cache response", zap.Error(err))
		return nil
	}
	return &resp
}
