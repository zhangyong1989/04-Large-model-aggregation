package model

import (
	"time"

	"github.com/google/uuid"
)

type RequestLog struct {
	ID             string    `json:"id" gorm:"primaryKey;size:36"`
	TraceID        string    `json:"trace_id" gorm:"size:36;index"`
	TenantID       int64     `json:"tenant_id" gorm:"index"`
	ApiKeyID       int64     `json:"api_key_id"`
	ModelRequested string    `json:"model_requested" gorm:"size:64"`
	ModelActual    string    `json:"model_actual" gorm:"size:64"`
	ProviderID     string    `json:"provider_id" gorm:"size:32"`
	IsStream       bool      `json:"is_stream"`
	InputTokens    int       `json:"input_tokens"`
	OutputTokens   int       `json:"output_tokens"`
	TotalTokens    int       `json:"total_tokens"`
	Cost           float64   `json:"cost" gorm:"type:decimal(10,6)"`
	Revenue        float64   `json:"revenue" gorm:"type:decimal(10,6)"`
	TTFTMs         int       `json:"ttft_ms"`
	TotalLatencyMs int       `json:"total_latency_ms"`
	StatusCode     int       `json:"status_code"`
	ErrorType      string    `json:"error_type" gorm:"size:32"`
	IsCacheHit     bool      `json:"is_cache_hit"`
	IsFallback     bool      `json:"is_fallback"`
	FallbackFrom   string    `json:"fallback_from" gorm:"size:64"`
	UserAgent      string    `json:"user_agent" gorm:"size:256"`
	ClientIP       string    `json:"client_ip" gorm:"size:45"`
	CreatedAt      time.Time `json:"created_at" gorm:"index"`
}

func (RequestLog) TableName() string { return "request_log" }

func NewRequestLog() *RequestLog {
	return &RequestLog{ID: uuid.New().String(), CreatedAt: time.Now()}
}
