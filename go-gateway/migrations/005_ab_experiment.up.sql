-- Phase 4: A/B 实验框架
-- 依赖: Phase 1 (001_init)

-- ============================================================
-- 1. A/B 实验表
-- ============================================================
CREATE TABLE IF NOT EXISTS ab_experiment (
    id              BIGSERIAL PRIMARY KEY,
    name            VARCHAR(128) NOT NULL UNIQUE,
    description     TEXT,
    status          VARCHAR(16) NOT NULL DEFAULT 'draft',  -- draft / running / paused / completed
    -- 流量分配: 模型 -> 权重 百分比 (总和 = 100)
    -- e.g. {"gpt-4o": 50, "claude-sonnet-4-20250514": 30, "gemini-2.5-pro": 20}
    variants        JSONB NOT NULL DEFAULT '{}',
    -- 适用条件 (可选筛选)
    tenant_id       BIGINT DEFAULT 0,                      -- 0 = 全部租户
    model_filter    VARCHAR(64),                           -- 请求模型匹配 (null = 全部)
    -- 实验时间范围
    start_at        TIMESTAMPTZ,
    end_at          TIMESTAMPTZ,
    -- 统计
    total_requests  BIGINT DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_ab_experiment_status ON ab_experiment(status);

-- ============================================================
-- 2. A/B 实验结果表
-- ============================================================
CREATE TABLE IF NOT EXISTS ab_experiment_result (
    id              BIGSERIAL PRIMARY KEY,
    experiment_id   BIGINT NOT NULL REFERENCES ab_experiment(id) ON DELETE CASCADE,
    variant_model   VARCHAR(64) NOT NULL,
    -- 聚合指标
    request_count   BIGINT DEFAULT 0,
    total_tokens    BIGINT DEFAULT 0,
    total_cost      DECIMAL(12,4) DEFAULT 0,
    total_latency_ms BIGINT DEFAULT 0,
    error_count     BIGINT DEFAULT 0,
    -- 用于计算平均值
    avg_latency_ms  DECIMAL(10,2) DEFAULT 0,
    p95_latency_ms  DECIMAL(10,2) DEFAULT 0,
    avg_tokens      DECIMAL(10,2) DEFAULT 0,
    updated_at      TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(experiment_id, variant_model)
);

CREATE INDEX idx_ab_result_experiment ON ab_experiment_result(experiment_id);
