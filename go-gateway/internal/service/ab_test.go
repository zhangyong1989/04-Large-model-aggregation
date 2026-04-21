package service

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestABService_SelectVariant(t *testing.T) {
	svc := &ABService{}

	t.Run("empty variants", func(t *testing.T) {
		result := svc.selectVariant(map[string]float64{})
		assert.Empty(t, result)
	})

	t.Run("single variant", func(t *testing.T) {
		result := svc.selectVariant(map[string]float64{"gpt-4o": 100})
		assert.Equal(t, "gpt-4o", result)
	})

	t.Run("multiple variants distribution", func(t *testing.T) {
		variants := map[string]float64{
			"gpt-4o":   50,
			"claude-3": 30,
			"gemini":   20,
		}
		counts := make(map[string]int)
		for i := 0; i < 10000; i++ {
			selected := svc.selectVariant(variants)
			counts[selected]++
		}
		// 验证每个变体都被选中过
		assert.Greater(t, counts["gpt-4o"], 0)
		assert.Greater(t, counts["claude-3"], 0)
		assert.Greater(t, counts["gemini"], 0)
		// 大致符合权重分布 (允许 ±10%)
		assert.InDelta(t, 5000, counts["gpt-4o"], 1000)
		assert.InDelta(t, 3000, counts["claude-3"], 1000)
		assert.InDelta(t, 2000, counts["gemini"], 1000)
	})
}

func TestABVariantsJSON(t *testing.T) {
	variantsJSON := `{"gpt-4o": 50, "claude-sonnet-4-20250514": 30, "gemini-2.5-pro": 20}`
	var variants map[string]float64
	err := json.Unmarshal([]byte(variantsJSON), &variants)
	assert.NoError(t, err)
	assert.Equal(t, float64(50), variants["gpt-4o"])
	assert.Equal(t, float64(30), variants["claude-sonnet-4-20250514"])
	assert.Equal(t, float64(20), variants["gemini-2.5-pro"])
}
