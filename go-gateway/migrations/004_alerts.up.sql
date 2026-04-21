-- Phase 4: 告警规则配置
-- 依赖: Phase 3 (003_billing)

-- ============================================================
-- 1. 告警规则表
-- ============================================================
CREATE TABLE IF NOT EXISTS alert_rule (
    id              BIGSERIAL PRIMARY KEY,
    name            VARCHAR(128) NOT NULL,              -- 规则名称
    type            VARCHAR(32) NOT NULL,               -- 规则类型: budget_threshold, daily_spike, per_request_cost, platform_cost, error_rate, latency
    severity        VARCHAR(16) NOT NULL DEFAULT 'warning', -- info / warning / critical
    enabled         BOOLEAN DEFAULT TRUE,
    -- 条件参数 (JSON): {"threshold": 0.8, "multiplier": 3, "window_minutes": 60, ...}
    condition       JSONB NOT NULL DEFAULT '{}',
    -- 作用范围: 0 = 全局, >0 = 指定租户
    tenant_id       BIGINT DEFAULT 0,
    -- 触发动作: notify_admin, notify_tenant, reject, degrade, webhook
    actions         JSONB NOT NULL DEFAULT '["notify_admin"]',
    -- 通知渠道配置: {"webhook_url": "https://...", "email": "...", ...}
    channels        JSONB NOT NULL DEFAULT '{}',
    -- 静默期 (秒): 同一规则在此时间内不重复触发
    silence_seconds INT DEFAULT 3600,
    description     TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_alert_rule_type ON alert_rule(type);
CREATE INDEX idx_alert_rule_tenant ON alert_rule(tenant_id);
CREATE INDEX idx_alert_rule_enabled ON alert_rule(enabled);

-- ============================================================
-- 2. 告警历史表
-- ============================================================
CREATE TABLE IF NOT EXISTS alert_history (
    id              BIGSERIAL PRIMARY KEY,
    rule_id         BIGINT NOT NULL REFERENCES alert_rule(id) ON DELETE CASCADE,
    rule_name       VARCHAR(128) NOT NULL,
    type            VARCHAR(32) NOT NULL,
    severity        VARCHAR(16) NOT NULL,
    tenant_id       BIGINT DEFAULT 0,
    -- 触发详情 (JSON)
    details         JSONB NOT NULL DEFAULT '{}',
    -- 触发值
    triggered_value DECIMAL(12,4) DEFAULT 0,
    threshold_value DECIMAL(12,4) DEFAULT 0,
    -- 通知状态
    notified        BOOLEAN DEFAULT FALSE,
    resolved        BOOLEAN DEFAULT FALSE,
    resolved_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_alert_history_rule ON alert_history(rule_id);
CREATE INDEX idx_alert_history_tenant ON alert_history(tenant_id);
CREATE INDEX idx_alert_history_created ON alert_history(created_at DESC);
CREATE INDEX idx_alert_history_severity ON alert_history(severity);

-- ============================================================
-- 3. 初始化默认告警规则
-- ============================================================
INSERT INTO alert_rule (name, type, severity, condition, actions, channels, silence_seconds, description) VALUES
  ('租户接近月度预算', 'budget_threshold', 'warning',
   '{"threshold": 0.8}',
   '["notify_admin", "notify_tenant"]', '{}', 3600,
   '租户月度花费达到预算的80%时触发'),

  ('租户超出月度预算', 'budget_exceeded', 'critical',
   '{"threshold": 1.0}',
   '["notify_admin", "notify_tenant", "reject"]', '{}', 1800,
   '租户月度花费达到或超出预算时触发'),

  ('租户单日消费突增', 'daily_spike', 'warning',
   '{"multiplier": 3, "min_amount": 10}',
   '["notify_admin"]', '{}', 7200,
   '当日消费超过近7日均值3倍时触发'),

  ('单次请求成本异常', 'per_request_cost', 'warning',
   '{"max_cost": 10}',
   '["notify_admin", "log_detail"]', '{}', 300,
   '单次请求成本超过10元时触发'),

  ('平台总成本超出日预算', 'platform_cost', 'critical',
   '{"daily_budget": 5000}',
   '["notify_admin"]', '{}', 3600,
   '平台当日总成本超出设定预算时触发'),

  ('供应商错误率过高', 'error_rate', 'critical',
   '{"threshold": 0.1, "window_minutes": 10, "min_requests": 50}',
   '["notify_admin"]', '{}', 600,
   '供应商10分钟内错误率超过10%时触发'),

  ('请求延迟过高', 'high_latency', 'warning',
   '{"p95_threshold_ms": 30000, "window_minutes": 10}',
   '["notify_admin"]', '{}', 600,
   'P95延迟超过30秒时触发')

ON CONFLICT DO NOTHING;
