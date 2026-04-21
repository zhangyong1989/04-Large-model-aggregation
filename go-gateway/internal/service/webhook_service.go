package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"

	"llm-gateway/internal/config"
	"llm-gateway/internal/model"
	"llm-gateway/internal/repo"
)

// WebhookEvent Webhook 事件类型
type WebhookEvent struct {
	Type      string      `json:"type"`      // alert, billing, error, audit
	Timestamp string      `json:"timestamp"`
	Data      interface{} `json:"data"`
}

// WebhookService Webhook 通知服务
type WebhookService struct {
	webhookRepo *repo.WebhookConfigRepo
	cfg         config.WebhookConfig
	logger      *zap.Logger
	client      *http.Client
}

func NewWebhookService(webhookRepo *repo.WebhookConfigRepo, cfg config.WebhookConfig, logger *zap.Logger) *WebhookService {
	timeout := time.Duration(cfg.TimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	return &WebhookService{
		webhookRepo: webhookRepo,
		cfg:         cfg,
		logger:      logger,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// Send 发送 Webhook 事件
func (s *WebhookService) Send(ctx context.Context, eventType string, data interface{}) {
	if !s.cfg.Enabled {
		return
	}

	webhooks, err := s.webhookRepo.ListEnabled()
	if err != nil {
		s.logger.Error("list webhooks", zap.Error(err))
		return
	}

	event := WebhookEvent{
		Type:      eventType,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Data:      data,
	}

	for _, wh := range webhooks {
		// 检查事件类型是否匹配
		if !s.matchEvent(wh.Events, eventType) {
			continue
		}
		go s.sendToWebhook(ctx, &wh, &event)
	}

	// 也发送到配置文件中的 URL
	for _, url := range s.cfg.URLs {
		wh := &model.WebhookConfig{URL: url}
		go s.sendToWebhook(ctx, wh, &event)
	}
}

func (s *WebhookService) sendToWebhook(ctx context.Context, wh *model.WebhookConfig, event *WebhookEvent) {
	body, err := json.Marshal(event)
	if err != nil {
		s.logger.Error("marshal webhook event", zap.Error(err))
		return
	}

	maxRetries := s.cfg.MaxRetries
	if maxRetries <= 0 {
		maxRetries = 3
	}

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			// 指数退避
			time.Sleep(time.Duration(attempt*attempt) * time.Second)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, wh.URL, bytes.NewReader(body))
		if err != nil {
			s.logger.Error("create webhook request", zap.Error(err))
			return
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "LLM-Gateway-Webhook/1.0")
		req.Header.Set("X-Webhook-Event", event.Type)

		// HMAC 签名
		if wh.Secret != "" {
			sig := computeHMAC(body, wh.Secret)
			req.Header.Set("X-Webhook-Signature", "sha256="+sig)
		}

		resp, err := s.client.Do(req)
		if err != nil {
			s.logger.Warn("webhook request failed",
				zap.String("url", wh.URL),
				zap.Int("attempt", attempt+1),
				zap.Error(err))
			if wh.ID > 0 {
				s.webhookRepo.RecordFailure(wh.ID)
			}
			continue
		}
		resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if wh.ID > 0 {
				s.webhookRepo.RecordTrigger(wh.ID)
			}
			s.logger.Debug("webhook sent",
				zap.String("url", wh.URL),
				zap.String("event", event.Type))
			return
		}

		s.logger.Warn("webhook non-2xx response",
			zap.String("url", wh.URL),
			zap.Int("status", resp.StatusCode),
			zap.Int("attempt", attempt+1))
	}

	s.logger.Error("webhook exhausted retries",
		zap.String("url", wh.URL),
		zap.String("event", event.Type))
}

func (s *WebhookService) matchEvent(events string, eventType string) bool {
	if events == "" || events == "*" {
		return true
	}
	for _, e := range strings.Split(events, ",") {
		if strings.TrimSpace(e) == eventType {
			return true
		}
	}
	return false
}

func computeHMAC(body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// SendAlert 发送告警事件
func (s *WebhookService) SendAlert(ctx context.Context, alertName string, message string, severity string) {
	s.Send(ctx, "alert", map[string]string{
		"alert_name": alertName,
		"message":    message,
		"severity":   severity,
	})
}

// SendAudit 发送审计事件
func (s *WebhookService) SendAudit(ctx context.Context, action string, detail string) {
	s.Send(ctx, "audit", map[string]string{
		"action": action,
		"detail": detail,
	})
}

// FormatAlertPayload 格式化告警 payload
func FormatAlertPayload(ruleName, message string, value float64) map[string]interface{} {
	return map[string]interface{}{
		"rule_name": ruleName,
		"message":   message,
		"value":     fmt.Sprintf("%.4f", value),
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}
}
