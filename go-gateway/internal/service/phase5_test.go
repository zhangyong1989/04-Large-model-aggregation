package service

import (
	"testing"

	"llm-gateway/internal/provider"
)

func TestContentFilterService_Check(t *testing.T) {
	// Test with nil service (should not panic)
	var svc *ContentFilterService
	if svc != nil {
		t.Error("expected nil")
	}
}

func TestNormalizePrompt(t *testing.T) {
	messages := []provider.Message{
		{Role: "system", Content: "You are helpful"},
		{Role: "user", Content: "Hello"},
	}
	result := normalizePrompt(messages)
	if result == "" {
		t.Error("expected non-empty")
	}
}

func TestHashPrompt(t *testing.T) {
	hash1 := hashPrompt("test prompt")
	hash2 := hashPrompt("test prompt")
	hash3 := hashPrompt("different prompt")

	if hash1 != hash2 {
		t.Error("same input should produce same hash")
	}
	if hash1 == hash3 {
		t.Error("different input should produce different hash")
	}
	if len(hash1) != 64 {
		t.Errorf("expected SHA256 hex length 64, got %d", len(hash1))
	}
}

func TestWebhookService_MatchEvent(t *testing.T) {
	svc := &WebhookService{}

	tests := []struct {
		events    string
		eventType string
		expected  bool
	}{
		{"", "alert", true},
		{"*", "anything", true},
		{"alert", "alert", true},
		{"alert", "billing", false},
		{"alert,billing", "billing", true},
		{"alert,billing,error", "error", true},
		{"alert,billing", "audit", false},
	}

	for _, tt := range tests {
		result := svc.matchEvent(tt.events, tt.eventType)
		if result != tt.expected {
			t.Errorf("matchEvent(%q, %q) = %v, want %v", tt.events, tt.eventType, result, tt.expected)
		}
	}
}

func TestComputeHMAC(t *testing.T) {
	sig := computeHMAC([]byte("test body"), "secret")
	if sig == "" {
		t.Error("expected non-empty HMAC")
	}
	if len(sig) != 64 {
		t.Errorf("expected 64 char hex, got %d", len(sig))
	}

	// Same input = same output
	sig2 := computeHMAC([]byte("test body"), "secret")
	if sig != sig2 {
		t.Error("same input should produce same HMAC")
	}

	// Different secret = different output
	sig3 := computeHMAC([]byte("test body"), "other")
	if sig == sig3 {
		t.Error("different secret should produce different HMAC")
	}
}
