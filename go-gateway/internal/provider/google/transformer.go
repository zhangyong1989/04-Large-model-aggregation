package google

import (
	"fmt"
	"time"

	"llm-gateway/internal/provider"
)

// --- Gemini API 请求/响应结构 ---

type geminiRequest struct {
	Contents         []geminiContent        `json:"contents"`
	SystemInstruction *geminiContent         `json:"systemInstruction,omitempty"`
	GenerationConfig *generationConfig      `json:"generationConfig,omitempty"`
	Tools            []geminiTool           `json:"tools,omitempty"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text       string          `json:"text,omitempty"`
	InlineData *inlineData     `json:"inlineData,omitempty"`
	FuncCall   *funcCall       `json:"functionCall,omitempty"`
	FuncResp   *funcResponse   `json:"functionResponse,omitempty"`
}

type inlineData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

type funcCall struct {
	Name string `json:"name"`
	Args any    `json:"args"`
}

type funcResponse struct {
	Name     string `json:"name"`
	Response any    `json:"response"`
}

type generationConfig struct {
	Temperature     *float64 `json:"temperature,omitempty"`
	TopP            *float64 `json:"topP,omitempty"`
	MaxOutputTokens *int     `json:"maxOutputTokens,omitempty"`
	StopSequences   []string `json:"stopSequences,omitempty"`
	ResponseMimeType string  `json:"responseMimeType,omitempty"`
}

type geminiTool struct {
	FunctionDeclarations []funcDeclaration `json:"functionDeclarations,omitempty"`
}

type funcDeclaration struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Parameters  any    `json:"parameters,omitempty"`
}

type geminiResponse struct {
	Candidates    []geminiCandidate `json:"candidates"`
	UsageMetadata *usageMetadata    `json:"usageMetadata,omitempty"`
}

type geminiCandidate struct {
	Content      *geminiContent `json:"content,omitempty"`
	FinishReason string         `json:"finishReason,omitempty"`
}

type usageMetadata struct {
	PromptTokenCount     int `json:"promptTokenCount"`
	CandidatesTokenCount int `json:"candidatesTokenCount"`
	TotalTokenCount      int `json:"totalTokenCount"`
}

// --- 转换函数 ---

func toGeminiRequest(req *provider.ChatRequest) *geminiRequest {
	gr := &geminiRequest{
		GenerationConfig: &generationConfig{
			Temperature:   req.Temperature,
			TopP:          req.TopP,
			MaxOutputTokens: req.MaxTokens,
			StopSequences: req.Stop,
		},
	}

	// JSON mode
	if req.ResponseFormat != nil && req.ResponseFormat.Type == "json_object" {
		gr.GenerationConfig.ResponseMimeType = "application/json"
	}

	// 转换消息
	for _, msg := range req.Messages {
		if msg.Role == "system" {
			if text, ok := msg.Content.(string); ok {
				gr.SystemInstruction = &geminiContent{
					Parts: []geminiPart{{Text: text}},
				}
			}
			continue
		}

		gc := geminiContent{
			Role: mapRole(msg.Role),
		}

		switch content := msg.Content.(type) {
		case string:
			gc.Parts = append(gc.Parts, geminiPart{Text: content})
		case []interface{}:
			for _, part := range content {
				if m, ok := part.(map[string]interface{}); ok {
					gp := convertPart(m)
					if gp != nil {
						gc.Parts = append(gc.Parts, *gp)
					}
				}
			}
		}

		gr.Contents = append(gr.Contents, gc)
	}

	// 转换 tools
	if len(req.Tools) > 0 {
		tool := geminiTool{}
		for _, t := range req.Tools {
			tool.FunctionDeclarations = append(tool.FunctionDeclarations, funcDeclaration{
				Name:        t.Function.Name,
				Description: t.Function.Description,
				Parameters:  t.Function.Parameters,
			})
		}
		gr.Tools = append(gr.Tools, tool)
	}

	return gr
}

func convertPart(m map[string]interface{}) *geminiPart {
	typ, _ := m["type"].(string)
	switch typ {
	case "text":
		text, _ := m["text"].(string)
		return &geminiPart{Text: text}
	case "image_url":
		if imgURLMap, ok := m["image_url"].(map[string]interface{}); ok {
			url, _ := imgURLMap["url"].(string)
			mime, b64 := parseGeminiImageURI(url)
			return &geminiPart{
				InlineData: &inlineData{
					MimeType: mime,
					Data:     b64,
				},
			}
		}
	}
	return nil
}

// parseGeminiImageURI extracts MIME and base64 data from a data URI
func parseGeminiImageURI(url string) (mime, base64Data string) {
	if len(url) > 5 && url[:5] == "data:" {
		commaIdx := -1
		for i, c := range url {
			if c == ',' {
				commaIdx = i
				break
			}
		}
		if commaIdx > 0 {
			header := url[5:commaIdx]
			// extract MIME (before ;)
			for i := 0; i < len(header); i++ {
				if header[i] == ';' {
					return header[:i], url[commaIdx+1:]
				}
			}
			return header, url[commaIdx+1:]
		}
	}
	return "image/jpeg", url
}

func mapRole(role string) string {
	switch role {
	case "assistant":
		return "model"
	case "user":
		return "user"
	default:
		return "user"
	}
}

func fromGeminiResponse(gr *geminiResponse, model string) *provider.ChatResponse {
	resp := &provider.ChatResponse{
		ID:      fmt.Sprintf("chatcmpl-%d", time.Now().UnixNano()),
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   model,
	}

	for i, candidate := range gr.Candidates {
		content := ""
		if candidate.Content != nil {
			for _, part := range candidate.Content.Parts {
				content += part.Text
			}
		}

		resp.Choices = append(resp.Choices, provider.Choice{
			Index: i,
			Message: provider.Message{
				Role:    "assistant",
				Content: content,
			},
			FinishReason: mapFinishReason(candidate.FinishReason),
		})
	}

	if gr.UsageMetadata != nil {
		resp.Usage = provider.Usage{
			PromptTokens:     gr.UsageMetadata.PromptTokenCount,
			CompletionTokens: gr.UsageMetadata.CandidatesTokenCount,
			TotalTokens:      gr.UsageMetadata.TotalTokenCount,
		}
	}

	return resp
}

func fromGeminiStreamChunk(gr *geminiResponse, model string) *provider.ChatChunk {
	if len(gr.Candidates) == 0 {
		return nil
	}

	chunk := &provider.ChatChunk{
		ID:      fmt.Sprintf("chatcmpl-%d", time.Now().UnixNano()),
		Object:  "chat.completion.chunk",
		Created: time.Now().Unix(),
		Model:   model,
	}

	for i, candidate := range gr.Candidates {
		delta := provider.Delta{}
		if candidate.Content != nil {
			for _, part := range candidate.Content.Parts {
				delta.Content += part.Text
			}
		}
		chunk.Choices = append(chunk.Choices, provider.ChunkChoice{
			Index:        i,
			Delta:        delta,
			FinishReason: mapFinishReason(candidate.FinishReason),
		})
	}

	if gr.UsageMetadata != nil {
		chunk.Usage = &provider.Usage{
			PromptTokens:     gr.UsageMetadata.PromptTokenCount,
			CompletionTokens: gr.UsageMetadata.CandidatesTokenCount,
			TotalTokens:      gr.UsageMetadata.TotalTokenCount,
		}
	}

	return chunk
}

func mapFinishReason(reason string) string {
	switch reason {
	case "STOP":
		return "stop"
	case "MAX_TOKENS":
		return "length"
	case "SAFETY":
		return "content_filter"
	case "RECITATION":
		return "content_filter"
	default:
		if reason != "" {
			return reason
		}
		return ""
	}
}
