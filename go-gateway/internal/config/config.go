package config

import "time"

type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	Database  DatabaseConfig  `mapstructure:"database"`
	Redis     RedisConfig     `mapstructure:"redis"`
	Router    RouterConfigV2  `mapstructure:"router"`
	RateLimit RateLimitConfig `mapstructure:"rate_limit"`
	Billing   BillingConfig   `mapstructure:"billing"`
	Admin     AdminConfig     `mapstructure:"admin"`
	Metrics   MetricsConfig   `mapstructure:"metrics"`
	Alert      AlertConfig      `mapstructure:"alert"`
	Multimodal    MultimodalConfig    `mapstructure:"multimodal"`
	SemanticCache SemanticCacheConfig `mapstructure:"semantic_cache"`
	ContentFilter ContentFilterConfig `mapstructure:"content_filter"`
	Webhook       WebhookConfig       `mapstructure:"webhook"`
	JWT           JWTConfig           `mapstructure:"jwt"`
	Logging       LoggingConfig       `mapstructure:"logging"`
	Security      SecurityConfig      `mapstructure:"security"`
}

type ServerConfig struct {
	Addr         string        `mapstructure:"addr"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
}

type DatabaseConfig struct {
	DSN            string        `mapstructure:"dsn"`
	MaxOpenConns   int           `mapstructure:"max_open_conns"`
	MaxIdleConns   int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

type TimeoutConfig struct {
	Connect time.Duration `mapstructure:"connect"`
	Total   time.Duration `mapstructure:"total"`
}

type RateLimitConfig struct {
	GlobalRPM        int `mapstructure:"global_rpm"`
	DefaultTenantRPM int `mapstructure:"default_tenant_rpm"`
	DefaultKeyRPM    int `mapstructure:"default_key_rpm"`
}

type LoggingConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

// BillingConfig 计费配置
type BillingConfig struct {
	Enabled    bool    `mapstructure:"enabled"`
	MarkupRate float64 `mapstructure:"markup_rate"` // 加价倍率 (revenue = cost * markup_rate)
}

// AdminConfig 管理后台配置
type AdminConfig struct {
	Token string `mapstructure:"token"` // Admin API 认证 Token
}

// MetricsConfig Prometheus 指标配置
type MetricsConfig struct {
	Enabled bool `mapstructure:"enabled"`
}

// AlertConfig 告警配置
type AlertConfig struct {
	Enabled     bool `mapstructure:"enabled"`
	IntervalSec int  `mapstructure:"interval_sec"`
}

// MultimodalConfig 多模态配置
type MultimodalConfig struct {
	MaxFileSize int64 `mapstructure:"max_file_size"` // 最大文件大小 (字节)
	MaxBodySize int64 `mapstructure:"max_body_size"` // 最大请求体大小 (字节)
}

// SemanticCacheConfig 语义缓存配置
type SemanticCacheConfig struct {
	Enabled         bool    `mapstructure:"enabled"`
	SimilarityThreshold float64 `mapstructure:"similarity_threshold"` // 默认 0.95
	TTLSeconds      int     `mapstructure:"ttl_seconds"`              // 缓存过期时间
	MaxEntries      int     `mapstructure:"max_entries"`              // 最大缓存条目
}

// ContentFilterConfig 内容安全过滤配置
type ContentFilterConfig struct {
	Enabled      bool     `mapstructure:"enabled"`
	BlockedWords []string `mapstructure:"blocked_words"` // 关键词黑名单
	BlockedRegex []string `mapstructure:"blocked_regex"` // 正则模式
	Action       string   `mapstructure:"action"`        // block / log / warn
}

// WebhookConfig Webhook 通知配置
type WebhookConfig struct {
	Enabled    bool     `mapstructure:"enabled"`
	URLs       []string `mapstructure:"urls"`
	TimeoutSec int      `mapstructure:"timeout_sec"`
	MaxRetries int      `mapstructure:"max_retries"`
}

// JWTConfig JWT 认证配置
type JWTConfig struct {
	Secret     string `mapstructure:"secret"`
	ExpireHour int    `mapstructure:"expire_hour"`
}

// SecurityConfig 安全配置
type SecurityConfig struct {
	CORS        CORSConfig        `mapstructure:"cors"`
	Login       LoginConfig       `mapstructure:"login"`
	IPAccess    IPAccessConfig    `mapstructure:"ip_access"`
	PromptGuard PromptGuardConfig `mapstructure:"prompt_guard"`
}

// CORSConfig CORS 跨域配置
type CORSConfig struct {
	AllowedOrigins   []string `mapstructure:"allowed_origins"`
	AllowedMethods   []string `mapstructure:"allowed_methods"`
	AllowedHeaders   []string `mapstructure:"allowed_headers"`
	ExposeHeaders    []string `mapstructure:"expose_headers"`
	AllowCredentials bool     `mapstructure:"allow_credentials"`
	MaxAge           int      `mapstructure:"max_age"` // 秒
}

// LoginConfig 登录安全配置
type LoginConfig struct {
	MaxAttemptsPerUser int `mapstructure:"max_attempts_per_user"` // 默认 5
	MaxAttemptsPerIP   int `mapstructure:"max_attempts_per_ip"`   // 默认 20
	LockoutMinutes     int `mapstructure:"lockout_minutes"`       // 默认 30
	WindowMinutes      int `mapstructure:"window_minutes"`        // 检测窗口（分钟），默认 15
}

// IPAccessConfig IP 访问控制配置
type IPAccessConfig struct {
	Enabled bool `mapstructure:"enabled"`
}

// PromptGuardConfig Prompt 注入检测配置
type PromptGuardConfig struct {
	Enabled bool `mapstructure:"enabled"`
}
