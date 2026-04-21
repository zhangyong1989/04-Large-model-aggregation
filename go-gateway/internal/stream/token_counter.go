package stream

import "llm-gateway/internal/provider"

// TokenCounter 流式过程中实时累计 token 用量
type TokenCounter struct {
	usage provider.Usage
}

func NewTokenCounter() *TokenCounter {
	return &TokenCounter{}
}

func (tc *TokenCounter) Add(chunk *provider.ChatChunk) {
	if chunk == nil {
		return
	}
	// 最后一个 chunk 通常包含完整 usage
	if chunk.Usage != nil {
		tc.usage = *chunk.Usage
		return
	}
	// 逐 chunk 近似统计输出 token（按 content 长度粗估）
	for _, c := range chunk.Choices {
		if len(c.Delta.Content) > 0 {
			tc.usage.CompletionTokens++
			tc.usage.TotalTokens++
		}
	}
}

func (tc *TokenCounter) Usage() provider.Usage {
	return tc.usage
}
