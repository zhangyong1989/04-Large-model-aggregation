package model

import "time"

// IPRule IP 访问控制规则
type IPRule struct {
	ID          int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID    *int64     `json:"tenant_id"`                                  // NULL = 全局规则
	IPPattern   string     `json:"ip_pattern" gorm:"size:64;not null"`         // 单IP / CIDR
	RuleType    string     `json:"rule_type" gorm:"size:10;default:deny"`      // allow / deny
	Description string     `json:"description" gorm:"size:256"`
	Enabled     bool       `json:"enabled" gorm:"default:true"`
	HitCount    int64      `json:"hit_count" gorm:"default:0"`
	ExpiresAt   *time.Time `json:"expires_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (IPRule) TableName() string { return "ip_rule" }

// PromptGuardRule Prompt 注入检测规则
type PromptGuardRule struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string    `json:"name" gorm:"size:128;not null"`
	Category  string    `json:"category" gorm:"size:32;not null"`    // jailbreak / info_leak / encoding / injection
	Pattern   string    `json:"pattern" gorm:"type:text;not null"`
	Score     int       `json:"score" gorm:"default:50"`             // 0-100
	Action    string    `json:"action" gorm:"size:16;default:warn"`  // block / warn / log / defend
	IsBuiltin bool      `json:"is_builtin" gorm:"default:false"`
	Enabled   bool      `json:"enabled" gorm:"default:true"`
	HitCount  int64     `json:"hit_count" gorm:"default:0"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (PromptGuardRule) TableName() string { return "prompt_guard_rule" }

// PromptGuardLog Prompt 注入检测日志
type PromptGuardLog struct {
	ID          int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID    *int64    `json:"tenant_id"`
	ApiKeyID    *int64    `json:"api_key_id"`
	RuleID      int64     `json:"rule_id"`
	RuleName    string    `json:"rule_name" gorm:"size:128"`
	Category    string    `json:"category" gorm:"size:32"`
	ActionTaken string    `json:"action_taken" gorm:"size:16"`
	RiskScore   int       `json:"risk_score"`
	MatchedText string    `json:"matched_text" gorm:"size:512"`
	ClientIP    string    `json:"client_ip" gorm:"size:45"`
	CreatedAt   time.Time `json:"created_at"`
}

func (PromptGuardLog) TableName() string { return "prompt_guard_log" }
