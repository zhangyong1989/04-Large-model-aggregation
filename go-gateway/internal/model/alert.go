package model

import "time"

// AlertRule 告警规则
type AlertRule struct {
	ID             int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name           string    `json:"name" gorm:"size:128;not null"`
	Type           string    `json:"type" gorm:"size:32;not null"`             // budget_threshold, budget_exceeded, daily_spike, per_request_cost, platform_cost, error_rate, high_latency
	Severity       string    `json:"severity" gorm:"size:16;default:warning"`  // info, warning, critical
	Enabled        bool      `json:"enabled" gorm:"default:true"`
	Condition      string    `json:"condition" gorm:"type:jsonb;default:'{}'"`
	TenantID       int64     `json:"tenant_id" gorm:"default:0"` // 0 = global
	Actions        string    `json:"actions" gorm:"type:jsonb;default:'[\"notify_admin\"]'"`
	Channels       string    `json:"channels" gorm:"type:jsonb;default:'{}'"`
	SilenceSeconds int       `json:"silence_seconds" gorm:"default:3600"`
	Description    string    `json:"description" gorm:"type:text"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (AlertRule) TableName() string { return "alert_rule" }

// AlertRuleType 告警规则类型常量
const (
	AlertTypeBudgetThreshold = "budget_threshold"
	AlertTypeBudgetExceeded  = "budget_exceeded"
	AlertTypeDailySpike      = "daily_spike"
	AlertTypePerRequestCost  = "per_request_cost"
	AlertTypePlatformCost    = "platform_cost"
	AlertTypeErrorRate       = "error_rate"
	AlertTypeHighLatency     = "high_latency"
)

// AlertSeverity 告警严重级别
const (
	SeverityInfo     = "info"
	SeverityWarning  = "warning"
	SeverityCritical = "critical"
)

// AlertHistory 告警触发历史
type AlertHistory struct {
	ID              int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	RuleID          int64      `json:"rule_id" gorm:"not null"`
	RuleName        string     `json:"rule_name" gorm:"size:128;not null"`
	Type            string     `json:"type" gorm:"size:32;not null"`
	Severity        string     `json:"severity" gorm:"size:16;not null"`
	TenantID        int64      `json:"tenant_id" gorm:"default:0"`
	Details         string     `json:"details" gorm:"type:jsonb;default:'{}'"`
	TriggeredValue  float64    `json:"triggered_value" gorm:"type:decimal(12,4);default:0"`
	ThresholdValue  float64    `json:"threshold_value" gorm:"type:decimal(12,4);default:0"`
	Notified        bool       `json:"notified" gorm:"default:false"`
	Resolved        bool       `json:"resolved" gorm:"default:false"`
	ResolvedAt      *time.Time `json:"resolved_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

func (AlertHistory) TableName() string { return "alert_history" }
