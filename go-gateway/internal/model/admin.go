package model

import "time"

// AdminUser 管理员用户
type AdminUser struct {
	ID           int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	Username     string     `json:"username" gorm:"size:64;uniqueIndex;not null"`
	PasswordHash string     `json:"-" gorm:"size:256;not null"`
	DisplayName  string     `json:"display_name" gorm:"size:128"`
	Role         string     `json:"role" gorm:"size:16;default:viewer"` // super_admin, admin, operator, viewer
	Status       int16      `json:"status" gorm:"default:1"`
	LastLoginAt  *time.Time `json:"last_login_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (AdminUser) TableName() string { return "admin_user" }

// 角色常量
const (
	RoleSuperAdmin = "super_admin"
	RoleAdmin      = "admin"
	RoleOperator   = "operator"
	RoleViewer     = "viewer"
)

// HasWriteAccess 是否有写权限
func (u *AdminUser) HasWriteAccess() bool {
	return u.Role == RoleSuperAdmin || u.Role == RoleAdmin || u.Role == RoleOperator
}

// IsAdmin 是否为管理员
func (u *AdminUser) IsAdmin() bool {
	return u.Role == RoleSuperAdmin || u.Role == RoleAdmin
}

// ContentFilterRule 内容过滤规则
type ContentFilterRule struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string    `json:"name" gorm:"size:128;not null"`
	RuleType  string    `json:"rule_type" gorm:"size:16;default:keyword"` // keyword, regex, model
	Pattern   string    `json:"pattern" gorm:"type:text;not null"`
	Action    string    `json:"action" gorm:"size:16;default:block"` // block, log, warn
	Severity  string    `json:"severity" gorm:"size:16;default:medium"`
	Enabled   bool      `json:"enabled" gorm:"default:true"`
	HitCount  int       `json:"hit_count" gorm:"default:0"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (ContentFilterRule) TableName() string { return "content_filter_rule" }

// WebhookConfig Webhook 配置
type WebhookConfig struct {
	ID            int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	Name          string     `json:"name" gorm:"size:128;not null"`
	URL           string     `json:"url" gorm:"type:text;not null"`
	Events        string     `json:"events" gorm:"size:256;default:alert"` // 逗号分隔
	Secret        string     `json:"-" gorm:"size:256"`
	Enabled       bool       `json:"enabled" gorm:"default:true"`
	LastTriggered *time.Time `json:"last_triggered"`
	FailureCount  int        `json:"failure_count" gorm:"default:0"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (WebhookConfig) TableName() string { return "webhook_config" }

// AuditLog 审计日志
type AuditLog struct {
	ID           int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	AdminUserID  int64     `json:"admin_user_id"`
	Action       string    `json:"action" gorm:"size:64;not null"`
	ResourceType string    `json:"resource_type" gorm:"size:32"`
	ResourceID   string    `json:"resource_id" gorm:"size:64"`
	Detail       string    `json:"detail" gorm:"type:text"`
	IPAddress    string    `json:"ip_address" gorm:"size:45"`
	Source       string    `json:"source" gorm:"size:16;default:admin"`      // admin / api / system
	Severity     string    `json:"severity" gorm:"size:8;default:info"`      // info / warn / critical
	TenantID     *int64    `json:"tenant_id"`
	Metadata     string    `json:"metadata,omitempty" gorm:"type:jsonb"`     // 扩展信息 JSON
	CreatedAt    time.Time `json:"created_at"`
}

func (AuditLog) TableName() string { return "audit_log" }
