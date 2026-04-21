package google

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

const defaultBaseURL = "https://generativelanguage.googleapis.com"

type GeminiProvider struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

type Option func(*GeminiProvider)

func WithBaseURL(url string) Option {
	return func(p *GeminiProvider) { p.baseURL = strings.TrimRight(url, "/") }
}

func New(apiKey string, opts ...Option) *GeminiProvider {
	p := &GeminiProvider{
		baseURL: defaultBaseURL,
		apiKey:  apiKey,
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

func (p *GeminiProvider) Name() string { return "google" }

func (p *GeminiProvider) ChatCompletion(ctx context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	gemReq := toGeminiRequest(req)
	body, err := json.Marshal(gemReq)
	if err != nil {
		return nil, fmt.Errorf("gemini marshal: %w", err)
	}

	url := fmt.Sprintf("%s/v1beta/models/%s:generateContent?key=%s",
		p.baseURL, req.Model, p.apiKey)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("gemini new request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("gemini request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, parseHTTPError(resp)
	}

	var result geminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("gemini decode: %w", err)
	}

	return fromGeminiResponse(&result, req.Model), nil
}

func (p *GeminiProvider) ChatCompletionStream(ctx context.Context, req *provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	gemReq := toGeminiRequest(req)
	body, err := json.Marshal(gemReq)
	if err != nil {
		return nil, fmt.Errorf("gemini marshal: %w", err)
	}

	url := fmt.Sprintf("%s/v1beta/models/%s:streamGenerateContent?alt=sse&key=%s",
		p.baseURL, req.Model, p.apiKey)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("gemini new request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	client := *p.httpClient
	client.Timeout = 0

	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("gemini stream failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, parseHTTPError(resp)
	}

	ch := make(chan provider.StreamEvent, 64)
	go readGeminiSSE(ctx, resp.Body, ch, req.Model)
	return ch, nil
}

func (p *GeminiProvider) ListModels(ctx context.Context) ([]provider.ModelInfo, error) {
	return []provider.ModelInfo{
		{ID: "gemini-2.5-pro", Object: "model", OwnedBy: "google"},
		{ID: "gemini-2.5-flash", Object: "model", OwnedBy: "google"},
		{ID: "gemini-2.0-flash", Object: "model", OwnedBy: "google"},
	}, nil
}

func (p *GeminiProvider) HealthCheck(ctx context.Context) error {
	url := fmt.Sprintf("%s/v1beta/models?key=%s&pageSize=1", p.baseURL, p.apiKey)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("gemini health check failed: status %d", resp.StatusCode)
	}
	return nil
}

func readGeminiSSE(ctx context.Context, body io.ReadCloser, ch chan<- provider.StreamEvent, model string) {
	defer close(ch)
	defer body.Close()

	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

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

		var gemResp geminiResponse
		if err := json.Unmarshal([]byte(data), &gemResp); err != nil {
			continue
		}

		chunk := fromGeminiStreamChunk(&gemResp, model)
		if chunk != nil {
			ch <- provider.StreamEvent{Chunk: chunk}
		}
	}

	ch <- provider.StreamEvent{Done: true}

	if err := scanner.Err(); err != nil {
		ch <- provider.StreamEvent{Err: err}
	}
}

func parseHTTPError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return fmt.Errorf("gemini API error (status %d): %s", resp.StatusCode, string(body))
}

var _ provider.LLMProvider = (*GeminiProvider)(nil)
