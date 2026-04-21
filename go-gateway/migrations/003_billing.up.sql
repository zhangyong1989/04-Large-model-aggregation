-- Phase 3: 成本管控 + 计费
-- 依赖: Phase 1 (001_init), Phase 2 (002_multi_provider)

-- ============================================================
-- 1. 租户预算配置表
-- ============================================================
CREATE TABLE IF NOT EXISTS tenant_budget (
    tenant_id       BIGINT PRIMARY KEY REFERENCES tenant(id),
    monthly_limit   DECIMAL(12,4) DEFAULT 0,         -- 月度预算上限(元), 0=不限
    daily_limit     DECIMAL(12,4) DEFAULT 0,         -- 日预算上限, 0=不限
    per_request_max DECIMAL(8,4) DEFAULT 0,          -- 单次请求成本上限, 0=不限
    alert_threshold DECIMAL(5,2) DEFAULT 0.80,       -- 预算告警阈值 (0.8 = 80%)
    action_on_limit VARCHAR(16) DEFAULT 'reject',    -- reject / degrade / notify
    degrade_model   VARCHAR(64),                     -- 降级目标模型 (action=degrade 时使用)
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

-- ============================================================
-- 2. 月度账单汇总表
-- ============================================================
CREATE TABLE IF NOT EXISTS billing_monthly (
    tenant_id           BIGINT NOT NULL REFERENCES tenant(id),
    year_month          VARCHAR(7) NOT NULL,          -- "2026-04"
    model_id            VARCHAR(64) NOT NULL,
    provider_id         VARCHAR(32) NOT NULL,
    total_requests      BIGINT DEFAULT 0,
    total_input_tokens  BIGINT DEFAULT 0,
    total_output_tokens BIGINT DEFAULT 0,
    total_cost          DECIMAL(12,4) DEFAULT 0,      -- 成本 (我方付给供应商)
    total_revenue       DECIMAL(12,4) DEFAULT 0,      -- 收入 (租户付给我方)
    profit              DECIMAL(12,4) DEFAULT 0,      -- 利润
    updated_at          TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (tenant_id, year_month, model_id, provider_id)
);
CREATE INDEX idx_billing_monthly_tenant ON billing_monthly(tenant_id, year_month);

-- ============================================================
-- 3. 增强 request_log 表 (新增字段)
-- ============================================================
ALTER TABLE request_log ADD COLUMN IF NOT EXISTS revenue DECIMAL(10,6) DEFAULT 0;
ALTER TABLE request_log ADD COLUMN IF NOT EXISTS is_fallback BOOLEAN DEFAULT FALSE;
ALTER TABLE request_log ADD COLUMN IF NOT EXISTS fallback_from VARCHAR(64);
ALTER TABLE request_log ADD COLUMN IF NOT EXISTS user_agent VARCHAR(256);
ALTER TABLE request_log ADD COLUMN IF NOT EXISTS client_ip VARCHAR(45);

-- ============================================================
-- 4. 为默认租户初始化预算 (宽松限制，方便开发)
-- ============================================================
INSERT INTO tenant_budget (tenant_id, monthly_limit, daily_limit, per_request_max, alert_threshold, action_on_limit)
VALUES (1, 1000.0000, 100.0000, 10.0000, 0.80, 'notify')
ON CONFLICT (tenant_id) DO NOTHING;

-- ============================================================
-- 注意: TimescaleDB hypertable 转换需在安装了 timescaledb 扩展的环境中手动执行:
--   CREATE EXTENSION IF NOT EXISTS timescaledb;
--   SELECT create_hypertable('request_log', 'created_at',
--       chunk_time_interval => INTERVAL '7 days',
--       migrate_data => true);
--   SELECT add_retention_policy('request_log', INTERVAL '90 days');
--   SELECT add_compression_policy('request_log', INTERVAL '7 days');
-- ============================================================
