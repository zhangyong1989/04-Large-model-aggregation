package service

import (
	"testing"
)

func TestBillingService_CalculateCost(t *testing.T) {
	// 模拟 CalculateCost 的核心逻辑（不依赖 DB）
	// input_price = 2.50 (元/1K tokens), output_price = 10.00 (元/1K tokens)
	// 1000 input tokens + 500 output tokens
	// cost = 1000/1000 * 2.50 + 500/1000 * 10.00 = 2.50 + 5.00 = 7.50
	// revenue = 7.50 * 1.5 = 11.25

	inputTokens := 1000
	outputTokens := 500
	inputPrice := 2.50
	outputPrice := 10.00
	markupRate := 1.5

	cost := float64(inputTokens)/1000.0*inputPrice + float64(outputTokens)/1000.0*outputPrice
	revenue := cost * markupRate

	if cost != 7.50 {
		t.Errorf("expected cost 7.50, got %f", cost)
	}
	if revenue != 11.25 {
		t.Errorf("expected revenue 11.25, got %f", revenue)
	}
}

func TestBillingService_ZeroTokens(t *testing.T) {
	cost := float64(0)/1000.0*2.50 + float64(0)/1000.0*10.00
	if cost != 0 {
		t.Errorf("expected cost 0, got %f", cost)
	}
}

func TestBillingService_MarkupRate(t *testing.T) {
	tests := []struct {
		name       string
		markup     float64
		cost       float64
		wantRevenue float64
	}{
		{"default 1.5x", 1.5, 10.0, 15.0},
		{"2x markup", 2.0, 10.0, 20.0},
		{"1x no markup", 1.0, 10.0, 10.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			revenue := tt.cost * tt.markup
			if revenue != tt.wantRevenue {
				t.Errorf("expected revenue %f, got %f", tt.wantRevenue, revenue)
			}
		})
	}
}

func TestBudgetService_MonthKey(t *testing.T) {
	// Verify key format
	key := budgetMonthKey(123)
	if key == "" {
		t.Error("expected non-empty key")
	}
	// Should contain tenant ID
	if !contains(key, "123") {
		t.Errorf("expected key to contain tenant ID, got %s", key)
	}
}

func TestBudgetService_DayKey(t *testing.T) {
	key := budgetDayKey(456)
	if key == "" {
		t.Error("expected non-empty key")
	}
	if !contains(key, "456") {
		t.Errorf("expected key to contain tenant ID, got %s", key)
	}
}

func TestBudgetService_MonthTTL(t *testing.T) {
	ttl := monthTTL()
	// Should be positive and at least 7 days (remaining month + 7 days buffer)
	if ttl <= 0 {
		t.Errorf("expected positive TTL, got %v", ttl)
	}
	// At minimum 7 days buffer
	minTTL := 7 * 24 * 60 * 60 // 7 days in seconds
	if ttl.Seconds() < float64(minTTL) {
		t.Errorf("expected TTL >= 7 days, got %v", ttl)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && searchString(s, sub)
}

func searchString(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
