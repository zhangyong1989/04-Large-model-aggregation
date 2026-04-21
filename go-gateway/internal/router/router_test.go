package router

import (
	"fmt"
	"testing"

	"llm-gateway/internal/config"
	"llm-gateway/internal/model"
	"llm-gateway/internal/provider"
)

func TestFilter_VisionCapability(t *testing.T) {
	f := NewFilter(nil)

	candidates := []Candidate{
		{
			Model:    &model.Model{ID: "gpt-4o", Capabilities: `{"vision": true, "function_calling": true}`},
			Provider: &model.Provider{ID: "openai"},
		},
		{
			Model:    &model.Model{ID: "deepseek-chat", Capabilities: `{"function_calling": true}`},
			Provider: &model.Provider{ID: "deepseek"},
		},
	}

	// 请求包含图片 → 只保留 vision=true 的模型
	req := &provider.ChatRequest{
		Model: "test",
		Messages: []provider.Message{
			{
				Role: "user",
				Content: []interface{}{
					map[string]interface{}{
						"type": "image_url",
						"image_url": map[string]interface{}{
							"url": "https://example.com/image.jpg",
						},
					},
				},
			},
		},
	}

	result := f.Apply(candidates, req)
	if len(result) != 1 {
		t.Fatalf("expected 1 candidate, got %d", len(result))
	}
	if result[0].Model.ID != "gpt-4o" {
		t.Errorf("expected gpt-4o, got %s", result[0].Model.ID)
	}
}

func TestFilter_ToolsCapability(t *testing.T) {
	f := NewFilter(nil)

	candidates := []Candidate{
		{
			Model:    &model.Model{ID: "gpt-4o", Capabilities: `{"function_calling": true}`},
			Provider: &model.Provider{ID: "openai"},
		},
		{
			Model:    &model.Model{ID: "simple-model", Capabilities: `{}`},
			Provider: &model.Provider{ID: "other"},
		},
	}

	req := &provider.ChatRequest{
		Model: "test",
		Messages: []provider.Message{{Role: "user", Content: "hello"}},
		Tools: []provider.Tool{
			{Type: "function", Function: provider.Function{Name: "test"}},
		},
	}

	result := f.Apply(candidates, req)
	if len(result) != 1 {
		t.Fatalf("expected 1 candidate, got %d", len(result))
	}
	if result[0].Model.ID != "gpt-4o" {
		t.Errorf("expected gpt-4o, got %s", result[0].Model.ID)
	}
}

func TestFilter_ContextWindow(t *testing.T) {
	f := NewFilter(nil)

	candidates := []Candidate{
		{
			Model:    &model.Model{ID: "small-model", ContextWindow: 4096, Capabilities: `{}`},
			Provider: &model.Provider{ID: "p1"},
		},
		{
			Model:    &model.Model{ID: "large-model", ContextWindow: 128000, Capabilities: `{}`},
			Provider: &model.Provider{ID: "p2"},
		},
	}

	// 大量文本 → 只有大窗口模型通过
	longContent := make([]byte, 50000) // ~16K tokens估算
	for i := range longContent {
		longContent[i] = 'a'
	}
	req := &provider.ChatRequest{
		Model: "test",
		Messages: []provider.Message{{Role: "user", Content: string(longContent)}},
	}

	result := f.Apply(candidates, req)
	if len(result) != 1 {
		t.Fatalf("expected 1 candidate, got %d", len(result))
	}
	if result[0].Model.ID != "large-model" {
		t.Errorf("expected large-model, got %s", result[0].Model.ID)
	}
}

func TestStrategy_CostRanking(t *testing.T) {
	s := NewStrategy(nil, config.DefaultStrategyWeights())

	candidates := []Candidate{
		{
			Model:    &model.Model{ID: "expensive", InputPrice: 10.0, OutputPrice: 30.0, MaxOutput: 4096},
			Provider: &model.Provider{ID: "p1"},
		},
		{
			Model:    &model.Model{ID: "cheap", InputPrice: 0.1, OutputPrice: 0.3, MaxOutput: 4096},
			Provider: &model.Provider{ID: "p2"},
		},
	}

	req := &provider.ChatRequest{
		Model: "test",
		Messages: []provider.Message{{Role: "user", Content: "hello"}},
	}

	scored := s.Rank(candidates, StrategyCost, req)
	if scored[0].Model.ID != "cheap" {
		t.Errorf("expected cheapest first, got %s", scored[0].Model.ID)
	}
}

func TestStrategy_QualityRanking(t *testing.T) {
	s := NewStrategy(nil, config.DefaultStrategyWeights())

	candidates := []Candidate{
		{
			Model:    &model.Model{ID: "low-quality", QualityScore: 0.3},
			Provider: &model.Provider{ID: "p1"},
		},
		{
			Model:    &model.Model{ID: "high-quality", QualityScore: 0.95},
			Provider: &model.Provider{ID: "p2"},
		},
	}

	req := &provider.ChatRequest{
		Model: "test",
		Messages: []provider.Message{{Role: "user", Content: "hello"}},
	}

	scored := s.Rank(candidates, StrategyQuality, req)
	if scored[0].Model.ID != "high-quality" {
		t.Errorf("expected highest quality first, got %s", scored[0].Model.ID)
	}
}

func TestBalancer_SingleCandidate(t *testing.T) {
	b := NewBalancer(nil)

	scored := []ScoredCandidate{
		{
			Candidate: Candidate{
				Model:    &model.Model{ID: "only"},
				Provider: &model.Provider{ID: "p1"},
			},
			Score: 1.0,
		},
	}

	pick := b.Pick(scored)
	if pick == nil {
		t.Fatal("expected a pick")
	}
	if pick.Model.ID != "only" {
		t.Errorf("expected 'only', got %s", pick.Model.ID)
	}
}

func TestBalancer_Empty(t *testing.T) {
	b := NewBalancer(nil)
	pick := b.Pick(nil)
	if pick != nil {
		t.Error("expected nil for empty candidates")
	}
}

func TestFallback_IsRetryable(t *testing.T) {
	fm := NewFallbackManager(nil, nil)

	tests := []struct {
		errMsg    string
		retryable bool
	}{
		{"openai API error (status 502): server error", true},
		{"openai API error (status 429): rate limited", true},
		{"openai API error (status 401): unauthorized", false},
		{"openai API error (status 400): bad request", false},
		{"content_policy violation", false},
		{"connection refused", true},
		{"timeout exceeded", true},
		{"deadline exceeded", true},
	}

	for _, tt := range tests {
		result := fm.isRetryable(fmt.Errorf("%s", tt.errMsg))
		if result != tt.retryable {
			t.Errorf("isRetryable(%q) = %v, want %v", tt.errMsg, result, tt.retryable)
		}
	}
}
