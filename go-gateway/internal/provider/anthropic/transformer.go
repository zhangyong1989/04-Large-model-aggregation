package anthropic

import (
	"fmt"
	"time"

	"llm-gateway/internal/provider"
)

// --- Anthropic Messages API 请求/响应结构 ---

type anthropicRequest struct {
	Model     string              `json:"model"`
	Messages  []anthropicMessage  `json:"messages"`
	System    string              `json:"system,omitempty"`
	MaxTokens int                 `json:"max_tokens"`
	Stream    bool                `json:"stream,omitempty"`
	Temp      *float64            `json:"temperature,omitempty"`
	TopP      *float64            `json:"top_p,omitempty"`
	StopSeqs  []string            `json:"stop_sequences,omitempty"`
	Tools     []anthropicTool     `json:"tools,omitempty"`
	ToolChoice any                `json:"tool_choice,omitempty"`
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"` // string 或 []contentBlock
}

type contentBlock struct {
	Type   string    `json:"type"`
	Text   string    `json:"text,omitempty"`
	Source *imgSource `json:"source,omitempty"`
}

type imgSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

type anthropicTool struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	InputSchema any    `json:"input_schema"`
}

type anthropicResponse struct {
	ID           string           `json:"id"`
	Type         string           `json:"type"`
	Role         string           `json:"role"`
	Content      []contentBlock   `json:"content"`
	Model        string           `json:"model"`
	StopReason   string           `json:"stop_reason"`
	Usage        *anthropicUsage  `json:"usage"`
}

type anthropicUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// --- SSE 事件结构 ---

type anthropicStreamEvent struct {
	Type    string                `json:"type"`
	Message *anthropicResponse    `json:"message,omitempty"`
	Delta   *anthropicDelta       `json:"delta,omitempty"`
	Usage   *anthropicUsage       `json:"usage,omitempty"`
	Error   *anthropicStreamError `json:"error,omitempty"`
	Index   int                   `json:"index,omitempty"`
}

type anthropicDelta struct {
	Type       string `json:"type,omitempty"`
	Text       string `json:"text,omitempty"`
	StopReason string `json:"stop_reason,omitempty"`
}

type anthropicStreamError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// --- 转换函数 ---

// toAnthropicRequest 将统一 ChatRequest 转为 Anthropic Messages API 格式
func toAnthropicRequest(req *provider.ChatRequest) *anthropicRequest {
	ar := &anthropicRequest{
		Model:     req.Model,
		MaxTokens: 4096, // Anthropic 要求必填 max_tokens
		Temp:      req.Temperature,
		TopP:      req.TopP,
		StopSeqs:  req.Stop,
	}

	if req.MaxTokens != nil {
		ar.MaxTokens = *req.MaxTokens
	}

	// 分离 system 消息和普通消息
	for _, msg := range req.Messages {
		if msg.Role == "system" {
			if text, ok := msg.Content.(string); ok {
				ar.System = text
			}
			continue
		}

		amsg := anthropicMessage{Role: msg.Role}

		switch content := msg.Content.(type) {
		case string:
			amsg.Content = content
		case []interface{}:
			var blocks []contentBlock
			for _, part := range content {
				if m, ok := part.(map[string]interface{}); ok {
					block := convertContentBlock(m)
					if block != nil {
						blocks = append(blocks, *block)
					}
				}
			}
			if len(blocks) > 0 {
				amsg.Content = blocks
			}
		}

		ar.Messages = append(ar.Messages, amsg)
	}

	// 转换 tools
	for _, tool := range req.Tools {
		ar.Tools = append(ar.Tools, anthropicTool{
			Name:        tool.Function.Name,
			Description: tool.Function.Description,
			InputSchema: tool.Function.Parameters,
		})
	}

	return ar
}

func convertContentBlock(m map[string]interface{}) *contentBlock {
	typ, _ := m["type"].(string)
	switch typ {
	case "text":
		text, _ := m["text"].(string)
		return &contentBlock{Type: "text", Text: text}
	case "image_url":
		if imgURLMap, ok := m["image_url"].(map[string]interface{}); ok {
			url, _ := imgURLMap["url"].(string)
			mime, b64 := parseImageDataURI(url)
			return &contentBlock{
				Type: "image",
				Source: &imgSource{
					Type:      "base64",
					MediaType: mime,
					Data:      b64,
				},
			}
		}
	}
	return nil
}

// parseImageDataURI extracts MIME and base64 data from a data URI or raw URL
func parseImageDataURI(url string) (mime, base64Data string) {
	if len(url) > 5 && url[:5] == "data:" {
		// data:image/jpeg;base64,/9j/4AAQ...
		commaIdx := -1
		for i, c := range url {
			if c == ',' {
				commaIdx = i
				break
			}
		}
		if commaIdx > 0 {
			header := url[5:commaIdx]
			parts := splitFirst(header, ";")
			mime = parts
			return mime, url[commaIdx+1:]
		}
	}
	return "image/jpeg", url
}

func splitFirst(s, sep string) string {
	for i := 0; i < len(s); i++ {
		if len(s[i:]) >= len(sep) && s[i:i+len(sep)] == sep {
			return s[:i]
		}
	}
	return s
}

// fromAnthropicResponse 将 Anthropic 响应转为统一 ChatResponse
func fromAnthropicResponse(ar *anthropicResponse, model string) *provider.ChatResponse {
	content := ""
	for _, block := range ar.Content {
		if block.Type == "text" {
			content += block.Text
		}
	}

	resp := &provider.ChatResponse{
		ID:      ar.ID,
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   model,
		Choices: []provider.Choice{{
			Index: 0,
			Message: provider.Message{
				Role:    "assistant",
				Content: content,
			},
			FinishReason: mapStopReason(ar.StopReason),
		}},
	}

	if ar.Usage != nil {
		resp.Usage = provider.Usage{
			PromptTokens:     ar.Usage.InputTokens,
			CompletionTokens: ar.Usage.OutputTokens,
			TotalTokens:      ar.Usage.InputTokens + ar.Usage.OutputTokens,
		}
	}

	return resp
}

// mapStopReason Anthropic stop_reason → OpenAI finish_reason
func mapStopReason(reason string) string {
	switch reason {
	case "end_turn":
		return "stop"
	case "max_tokens":
		return "length"
	case "tool_use":
		return "tool_calls"
	case "stop_sequence":
		return "stop"
	default:
		if reason != "" {
			return reason
		}
		return ""
	}
}

// Verify interface compliance
var _ provider.LLMProvider = (*AnthropicProvider)(nil)

func init() {
	_ = fmt.Sprintf // avoid unused import
}
