package anthropic

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"llm-gateway/internal/provider"
)

const (
	defaultBaseURL   = "https://api.anthropic.com"
	defaultAPIVersion = "2023-06-01"
)

type AnthropicProvider struct {
	baseURL    string
	apiKey     string
	apiVersion string
	httpClient *http.Client
}

type Option func(*AnthropicProvider)

func WithBaseURL(url string) Option {
	return func(p *AnthropicProvider) { p.baseURL = strings.TrimRight(url, "/") }
}

func WithAPIVersion(v string) Option {
	return func(p *AnthropicProvider) { p.apiVersion = v }
}

func New(apiKey string, opts ...Option) *AnthropicProvider {
	p := &AnthropicProvider{
		baseURL:    defaultBaseURL,
		apiKey:     apiKey,
		apiVersion: defaultAPIVersion,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 20,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

func (p *AnthropicProvider) Name() string { return "anthropic" }

func (p *AnthropicProvider) ChatCompletion(ctx context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	apiReq := toAnthropicRequest(req)
	apiReq.Stream = false

	body, err := json.Marshal(apiReq)
	if err != nil {
		return nil, fmt.Errorf("anthropic marshal: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		p.baseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("anthropic new request: %w", err)
	}
	p.setHeaders(httpReq)

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("anthropic request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, parseHTTPError(resp)
	}

	var result anthropicResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("anthropic decode: %w", err)
	}

	return fromAnthropicResponse(&result, req.Model), nil
}

func (p *AnthropicProvider) ChatCompletionStream(ctx context.Context, req *provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	apiReq := toAnthropicRequest(req)
	apiReq.Stream = true

	body, err := json.Marshal(apiReq)
	if err != nil {
		return nil, fmt.Errorf("anthropic marshal: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		p.baseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("anthropic new request: %w", err)
	}
	p.setHeaders(httpReq)

	client := *p.httpClient
	client.Timeout = 0

	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("anthropic stream failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, parseHTTPError(resp)
	}

	ch := make(chan provider.StreamEvent, 64)
	go readAnthropicSSE(ctx, resp.Body, ch, req.Model)
	return ch, nil
}

func (p *AnthropicProvider) ListModels(ctx context.Context) ([]provider.ModelInfo, error) {
	return []provider.ModelInfo{
		{ID: "claude-sonnet-4-20250514", Object: "model", OwnedBy: "anthropic"},
		{ID: "claude-3-5-haiku-20241022", Object: "model", OwnedBy: "anthropic"},
		{ID: "claude-3-opus-20240229", Object: "model", OwnedBy: "anthropic"},
	}, nil
}

func (p *AnthropicProvider) HealthCheck(ctx context.Context) error {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+"/v1/messages", nil)
	if err != nil {
		return err
	}
	p.setHeaders(httpReq)
	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return err
	}
	resp.Body.Close()
	// Anthropic 返回 405 (Method Not Allowed) 代表服务在线
	if resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode == http.StatusOK {
		return nil
	}
	if resp.StatusCode < 500 {
		return nil
	}
	return fmt.Errorf("anthropic health check failed: status %d", resp.StatusCode)
}

func (p *AnthropicProvider) setHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.apiKey)
	req.Header.Set("anthropic-version", p.apiVersion)
}

// readAnthropicSSE 解析 Anthropic SSE 流并转换为统一格式
func readAnthropicSSE(ctx context.Context, body io.ReadCloser, ch chan<- provider.StreamEvent, model string) {
	defer close(ch)
	defer body.Close()

	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var messageID string
	var inputTokens, outputTokens int

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			ch <- provider.StreamEvent{Err: ctx.Err()}
			return
		default:
		}

		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")

		var event anthropicStreamEvent
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			continue
		}

		switch event.Type {
		case "message_start":
			if event.Message != nil {
				messageID = event.Message.ID
				if event.Message.Usage != nil {
					inputTokens = event.Message.Usage.InputTokens
				}
			}

		case "content_block_delta":
			if event.Delta != nil && event.Delta.Text != "" {
				chunk := &provider.ChatChunk{
					ID:      messageID,
					Object:  "chat.completion.chunk",
					Model:   model,
					Choices: []provider.ChunkChoice{{
						Index: 0,
						Delta: provider.Delta{Content: event.Delta.Text},
					}},
				}
				ch <- provider.StreamEvent{Chunk: chunk}
			}

		case "message_delta":
			if event.Usage != nil {
				outputTokens = event.Usage.OutputTokens
			}
			stopReason := ""
			if event.Delta != nil {
				stopReason = mapStopReason(event.Delta.StopReason)
			}
			if stopReason != "" {
				chunk := &provider.ChatChunk{
					ID:      messageID,
					Object:  "chat.completion.chunk",
					Model:   model,
					Choices: []provider.ChunkChoice{{
						Index:        0,
						FinishReason: stopReason,
					}},
					Usage: &provider.Usage{
						PromptTokens:     inputTokens,
						CompletionTokens: outputTokens,
						TotalTokens:      inputTokens + outputTokens,
					},
				}
				ch <- provider.StreamEvent{Chunk: chunk}
			}

		case "message_stop":
			ch <- provider.StreamEvent{Done: true}
			return

		case "error":
			errMsg := "unknown error"
			if event.Error != nil {
				errMsg = event.Error.Message
			}
			ch <- provider.StreamEvent{Err: fmt.Errorf("anthropic stream error: %s", errMsg)}
			return
		}
	}

	if err := scanner.Err(); err != nil {
		ch <- provider.StreamEvent{Err: err}
	}
}

func parseHTTPError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return fmt.Errorf("anthropic API error (status %d): %s", resp.StatusCode, string(body))
}
