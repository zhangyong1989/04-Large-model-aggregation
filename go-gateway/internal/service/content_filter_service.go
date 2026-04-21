package service

import (
	"regexp"
	"strings"
	"sync"

	"go.uber.org/zap"

	"llm-gateway/internal/model"
	"llm-gateway/internal/provider"
	"llm-gateway/internal/repo"
)

// ContentFilterResult 过滤结果
type ContentFilterResult struct {
	Blocked  bool                    `json:"blocked"`
	Matches  []ContentFilterMatch    `json:"matches,omitempty"`
}

type ContentFilterMatch struct {
	RuleID   int64  `json:"rule_id"`
	RuleName string `json:"rule_name"`
	Pattern  string `json:"pattern"`
	Action   string `json:"action"`
	Severity string `json:"severity"`
}

// ContentFilterService 内容安全过滤服务
type ContentFilterService struct {
	filterRepo *repo.ContentFilterRepo
	logger     *zap.Logger

	mu       sync.RWMutex
	rules    []model.ContentFilterRule
	compiled map[int64]*regexp.Regexp
}

func NewContentFilterService(filterRepo *repo.ContentFilterRepo, logger *zap.Logger) *ContentFilterService {
	svc := &ContentFilterService{
		filterRepo: filterRepo,
		logger:     logger,
		compiled:   make(map[int64]*regexp.Regexp),
	}
	svc.RefreshRules()
	return svc
}

// RefreshRules 刷新规则缓存
func (s *ContentFilterService) RefreshRules() {
	rules, err := s.filterRepo.ListEnabled()
	if err != nil {
		s.logger.Error("load content filter rules", zap.Error(err))
		return
	}

	compiled := make(map[int64]*regexp.Regexp)
	for _, rule := range rules {
		if rule.RuleType == "regex" {
			re, err := regexp.Compile(rule.Pattern)
			if err != nil {
				s.logger.Warn("invalid regex pattern",
					zap.Int64("rule_id", rule.ID),
					zap.String("pattern", rule.Pattern),
					zap.Error(err))
				continue
			}
			compiled[rule.ID] = re
		}
	}

	s.mu.Lock()
	s.rules = rules
	s.compiled = compiled
	s.mu.Unlock()

	s.logger.Info("content filter rules refreshed", zap.Int("count", len(rules)))
}

// Check 检查消息内容
func (s *ContentFilterService) Check(messages []provider.Message) *ContentFilterResult {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := &ContentFilterResult{}

	// 合并所有消息内容
	var fullText strings.Builder
	for _, msg := range messages {
		switch c := msg.Content.(type) {
		case string:
			fullText.WriteString(c)
		case []interface{}:
			for _, part := range c {
				if m, ok := part.(map[string]interface{}); ok {
					if text, ok := m["text"].(string); ok {
						fullText.WriteString(text)
					}
				}
			}
		}
		fullText.WriteString(" ")
	}
	text := fullText.String()
	textLower := strings.ToLower(text)

	for _, rule := range s.rules {
		var matched bool

		switch rule.RuleType {
		case "keyword":
			matched = strings.Contains(textLower, strings.ToLower(rule.Pattern))
		case "regex":
			if re, ok := s.compiled[rule.ID]; ok {
				matched = re.MatchString(text)
			}
		}

		if matched {
			match := ContentFilterMatch{
				RuleID:   rule.ID,
				RuleName: rule.Name,
				Pattern:  rule.Pattern,
				Action:   rule.Action,
				Severity: rule.Severity,
			}
			result.Matches = append(result.Matches, match)

			if rule.Action == "block" {
				result.Blocked = true
			}

			// 异步更新命中计数
			go s.filterRepo.IncrementHitCount(rule.ID)
		}
	}

	return result
}
