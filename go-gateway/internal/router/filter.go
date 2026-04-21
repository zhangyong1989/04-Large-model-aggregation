package router

import (
	"encoding/json"

	"llm-gateway/internal/provider"
)

// Filter 能力筛选 + 可用性过滤
type Filter struct {
	healthChecker *HealthChecker
}

func NewFilter(hc *HealthChecker) *Filter {
	return &Filter{healthChecker: hc}
}

// Apply 对候选列表进行筛选，返回满足条件的候选
func (f *Filter) Apply(candidates []Candidate, req *provider.ChatRequest) []Candidate {
	var result []Candidate
	for _, c := range candidates {
		if f.matchCapabilities(c, req) && f.matchAvailability(c) {
			result = append(result, c)
		}
	}
	return result
}

// matchCapabilities 根据请求特征检查模型能力
func (f *Filter) matchCapabilities(c Candidate, req *provider.ChatRequest) bool {
	caps := parseModelCaps(c.Model.Capabilities)

	// 检查 vision：请求包含图片时，模型必须支持 vision
	if hasImageContent(req) && !caps["vision"] {
		return false
	}

	// 检查 function calling：请求包含 tools 时，模型必须支持
	if len(req.Tools) > 0 && !caps["function_calling"] {
		return false
	}

	// 检查 JSON mode
	if req.ResponseFormat != nil && req.ResponseFormat.Type == "json_object" && !caps["json_mode"] {
		return false
	}

	// 检查上下文窗口（粗略估算：每条消息约占4个token/字符比）
	estimatedTokens := estimateInputTokens(req)
	if c.Model.ContextWindow > 0 && estimatedTokens > c.Model.ContextWindow {
		return false
	}

	// 检查 max_tokens
	if req.MaxTokens != nil && c.Model.MaxOutput > 0 && *req.MaxTokens > c.Model.MaxOutput {
		return false
	}

	return true
}

// matchAvailability 检查供应商可用性
func (f *Filter) matchAvailability(c Candidate) bool {
	if f.healthChecker == nil {
		return true
	}
	return f.healthChecker.IsAvailable(c.Provider.ID)
}

// hasImageContent 检查请求中是否包含图片内容
func hasImageContent(req *provider.ChatRequest) bool {
	for _, msg := range req.Messages {
		switch content := msg.Content.(type) {
		case []interface{}:
			for _, part := range content {
				if m, ok := part.(map[string]interface{}); ok {
					if m["type"] == "image_url" {
						return true
					}
				}
			}
		}
	}
	return false
}

// estimateInputTokens 粗略估算输入 token 数
func estimateInputTokens(req *provider.ChatRequest) int {
	total := 0
	for _, msg := range req.Messages {
		switch content := msg.Content.(type) {
		case string:
			// 粗略估算：1 token ≈ 4 字符（英文）或 ≈ 1.5 字符（中文）
			total += len(content)/3 + 4 // +4 for message overhead
		case []interface{}:
			for _, part := range content {
				if m, ok := part.(map[string]interface{}); ok {
					if text, ok := m["text"].(string); ok {
						total += len(text)/3 + 4
					}
					if m["type"] == "image_url" {
						total += 1000 // 图片约占 ~1000 tokens
					}
				}
			}
		}
	}
	return total
}

func parseModelCaps(capJSON string) map[string]bool {
	caps := make(map[string]bool)
	if capJSON == "" || capJSON == "{}" {
		return caps
	}
	_ = json.Unmarshal([]byte(capJSON), &caps)
	return caps
}
