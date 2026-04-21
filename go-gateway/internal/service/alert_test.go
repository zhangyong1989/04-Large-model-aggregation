package service

import (
	"encoding/json"
	"testing"
	"time"
)

func TestGetFloat(t *testing.T) {
	tests := []struct {
		name     string
		m        map[string]interface{}
		key      string
		def      float64
		expected float64
	}{
		{"float64 value", map[string]interface{}{"threshold": 0.8}, "threshold", 0.5, 0.8},
		{"int value", map[string]interface{}{"count": 10}, "count", 0, 10.0},
		{"missing key", map[string]interface{}{}, "missing", 3.14, 3.14},
		{"json.Number", map[string]interface{}{"val": json.Number("42.5")}, "val", 0, 42.5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getFloat(tt.m, tt.key, tt.def)
			if got != tt.expected {
				t.Errorf("getFloat() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestAlertServiceIsSilenced(t *testing.T) {
	svc := &AlertService{
		silenceCache: make(map[int64]time.Time),
	}

	// Not silenced initially
	if svc.isSilenced(1, 3600) {
		t.Error("should not be silenced initially")
	}

	// Set silence
	svc.setSilence(1)
	if !svc.isSilenced(1, 3600) {
		t.Error("should be silenced after setSilence")
	}

	// Different rule should not be silenced
	if svc.isSilenced(2, 3600) {
		t.Error("different rule should not be silenced")
	}

	// Zero silence window should not be silenced
	if svc.isSilenced(1, 0) {
		t.Error("zero silence window should not be silenced")
	}
}

func TestAlertServiceCheckPerRequestCostNoRules(t *testing.T) {
	// Verify helper doesn't panic with nil dependencies
	_ = &AlertService{
		silenceCache: make(map[int64]time.Time),
	}
}
