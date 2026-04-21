package azure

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

// AzureOpenAIProvider Azure OpenAI 适配器
// Azure 使用不同的 URL 模式和认证方式
type AzureOpenAIProvider struct {
	resourceName string // Azure 资源名
	deploymentID string // 部署 ID（映射到 model name）
	apiKey       string
	apiVersion   string
	baseURL      string // 完整 base URL（可直接指定，优先于 resourceName）
	httpClient   *http.Client
}

type Option func(*AzureOpenAIProvider)

func WithResourceName(name string) Option {
	return func(p *AzureOpenAIProvider) { p.resourceName = name }
}

func WithDeploymentID(id string) Option {
	return func(p *AzureOpenAIProvider) { p.deploymentID = id }
}

func WithAPIVersion(v string) Option {
	return func(p *AzureOpenAIProvider) { p.apiVersion = v }
}

func WithBaseURL(url string) Option {
	return func(p *AzureOpenAIProvider) { p.baseURL = strings.TrimRight(url, "/") }
}

func New(apiKey string, opts ...Option) *AzureOpenAIProvider {
	p := &AzureOpenAIProvider{
		apiKey:     apiKey,
		apiVersion: "2024-02-01",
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

func (p *AzureOpenAIProvider) Name() string { return "azure-openai" }

func (p *AzureOpenAIProvider) getEndpoint(deployment string) string {
	if p.baseURL != "" {
		return fmt.Sprintf("%s/openai/deployments/%s", p.baseURL, deployment)
	}
	return fmt.Sprintf("https://%s.openai.azure.com/openai/deployments/%s",
		p.resourceName, deployment)
}

func (p *AzureOpenAIProvider) ChatCompletion(ctx context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	deployment := p.deploymentID
	if deployment == "" {
		deployment = req.Model
	}

	apiReq := toAzureRequest(req)
	apiReq.Stream = false

	body, err := json.Marshal(apiReq)
	if err != nil {
		return nil, fmt.Errorf("azure marshal: %w", err)
	}

	url := fmt.Sprintf("%s/chat/completions?api-version=%s",
		p.getEndpoint(deployment), p.apiVersion)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("azure new request: %w", err)
	}
	p.setHeaders(httpReq)

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("azure request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, parseHTTPError(resp)
	}

	var result provider.ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("azure decode: %w", err)
	}
	return &result, nil
}

func (p *AzureOpenAIProvider) ChatCompletionStream(ctx context.Context, req *provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	deployment := p.deploymentID
	if deployment == "" {
		deployment = req.Model
	}

	apiReq := toAzureRequest(req)
	apiReq.Stream = true
	apiReq.StreamOptions = &streamOptions{IncludeUsage: true}

	body, err := json.Marshal(apiReq)
	if err != nil {
		return nil, fmt.Errorf("azure marshal: %w", err)
	}

	url := fmt.Sprintf("%s/chat/completions?api-version=%s",
		p.getEndpoint(deployment), p.apiVersion)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("azure new request: %w", err)
	}
	p.setHeaders(httpReq)

	client := *p.httpClient
	client.Timeout = 0

	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("azure stream failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, parseHTTPError(resp)
	}

	ch := make(chan provider.StreamEvent, 64)
	go readSSEStream(ctx, resp.Body, ch)
	return ch, nil
}

func (p *AzureOpenAIProvider) ListModels(ctx context.Context) ([]provider.ModelInfo, error) {
	// Azure 不提供标准的 /models 接口，返回已知部署
	return []provider.ModelInfo{
		{ID: p.deploymentID, Object: "model", OwnedBy: "azure-openai"},
	}, nil
}

func (p *AzureOpenAIProvider) HealthCheck(ctx context.Context) error {
	deployment := p.deploymentID
	if deployment == "" {
		deployment = "gpt-4o"
	}

	url := fmt.Sprintf("%s/chat/completions?api-version=%s",
		p.getEndpoint(deployment), p.apiVersion)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url,
		bytes.NewReader([]byte(`{"messages":[{"role":"user","content":"hi"}],"max_tokens":1}`)))
	if err != nil {
		return err
	}
	p.setHeaders(httpReq)

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode >= 500 {
		return fmt.Errorf("azure health check failed: status %d", resp.StatusCode)
	}
	return nil
}

func (p *AzureOpenAIProvider) setHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api-key", p.apiKey)
}

// --- Azure 使用与 OpenAI 几乎相同的请求格式 ---

type azureRequest struct {
	provider.ChatRequest
	StreamOptions *streamOptions `json:"stream_options,omitempty"`
}

type streamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

func toAzureRequest(req *provider.ChatRequest) *azureRequest {
	return &azureRequest{ChatRequest: *req}
}

// readSSEStream 复用 OpenAI 的 SSE 解析逻辑
func readSSEStream(ctx context.Context, body io.ReadCloser, ch chan<- provider.StreamEvent) {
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
		if data == "[DONE]" {
			ch <- provider.StreamEvent{Done: true}
			return
		}

		var chunk provider.ChatChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			ch <- provider.StreamEvent{Err: fmt.Errorf("azure decode chunk: %w", err)}
			return
		}
		ch <- provider.StreamEvent{Chunk: &chunk}
	}

	if err := scanner.Err(); err != nil {
		ch <- provider.StreamEvent{Err: err}
	}
}

func parseHTTPError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return fmt.Errorf("azure API error (status %d): %s", resp.StatusCode, string(body))
}

var _ provider.LLMProvider = (*AzureOpenAIProvider)(nil)
