package openai

import "llm-gateway/internal/provider"

// apiRequest 是发往 OpenAI 的请求体，在统一 ChatRequest 基础上增加 OpenAI 特有字段
type apiRequest struct {
	provider.ChatRequest
	StreamOptions *streamOptions `json:"stream_options,omitempty"`
}

type streamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

// toAPIRequest 将统一请求转为 OpenAI 格式（OpenAI 本身就是协议原型，无需字段映射）
func toAPIRequest(req *provider.ChatRequest) *apiRequest {
	return &apiRequest{ChatRequest: *req}
}
