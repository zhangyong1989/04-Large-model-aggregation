-- Phase 1 MVP Schema

CREATE TABLE IF NOT EXISTS tenant (
    id            BIGSERIAL PRIMARY KEY,
    name          VARCHAR(128) NOT NULL,
    email         VARCHAR(256),
    status        SMALLINT DEFAULT 1,
    tier          VARCHAR(16) DEFAULT 'free',
    monthly_budget DECIMAL(12,4) DEFAULT 0,
    daily_budget   DECIMAL(12,4) DEFAULT 0,
    per_req_max    DECIMAL(8,4) DEFAULT 1.0,
    rate_limit_rpm INT DEFAULT 60,
    route_strategy VARCHAR(16) DEFAULT 'balanced',
    allowed_models JSONB,
    metadata       JSONB,
    created_at     TIMESTAMPTZ DEFAULT NOW(),
    updated_at     TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS api_key (
    id             BIGSERIAL PRIMARY KEY,
    tenant_id      BIGINT NOT NULL REFERENCES tenant(id),
    key_hash       VARCHAR(64) NOT NULL,
    key_prefix     VARCHAR(10) NOT NULL,
    name           VARCHAR(128),
    rate_limit_rpm INT DEFAULT 60,
    allowed_models JSONB,
    status         SMALLINT DEFAULT 1,
    last_used_at   TIMESTAMPTZ,
    expires_at     TIMESTAMPTZ,
    created_at     TIMESTAMPTZ DEFAULT NOW()
);
CREATE UNIQUE INDEX idx_api_key_hash ON api_key(key_hash);
CREATE INDEX idx_api_key_tenant ON api_key(tenant_id);

CREATE TABLE IF NOT EXISTS provider (
    id             VARCHAR(32) PRIMARY KEY,
    name           VARCHAR(64) NOT NULL,
    base_url       VARCHAR(512) NOT NULL,
    auth_config    JSONB NOT NULL,
    extra_headers  JSONB,
    openai_compat  BOOLEAN DEFAULT TRUE,
    priority       INT DEFAULT 100,
    status         SMALLINT DEFAULT 1,
    health_status  VARCHAR(16) DEFAULT 'healthy',
    last_check_at  TIMESTAMPTZ,
    created_at     TIMESTAMPTZ DEFAULT NOW(),
    updated_at     TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS model (
    id             VARCHAR(64) PRIMARY KEY,
    provider_id    VARCHAR(32) NOT NULL REFERENCES provider(id),
    display_name   VARCHAR(128),
    category       VARCHAR(32) NOT NULL DEFAULT 'chat',
    context_window INT NOT NULL,
    max_output     INT NOT NULL,
    input_price    DECIMAL(10,6) NOT NULL,
    output_price   DECIMAL(10,6) NOT NULL,
    capabilities   JSONB NOT NULL DEFAULT '{}',
    rpm_limit      INT DEFAULT 500,
    tpm_limit      INT DEFAULT 500000,
    quality_score  DECIMAL(5,3) DEFAULT 0.8,
    status         SMALLINT DEFAULT 1,
    created_at     TIMESTAMPTZ DEFAULT NOW(),
    updated_at     TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_model_provider ON model(provider_id);

CREATE TABLE IF NOT EXISTS request_log (
    id               VARCHAR(36) PRIMARY KEY,
    trace_id         VARCHAR(36),
    tenant_id        BIGINT,
    api_key_id       BIGINT,
    model_requested  VARCHAR(64),
    model_actual     VARCHAR(64),
    provider_id      VARCHAR(32),
    is_stream        BOOLEAN DEFAULT FALSE,
    input_tokens     INT DEFAULT 0,
    output_tokens    INT DEFAULT 0,
    total_tokens     INT DEFAULT 0,
    cost             DECIMAL(10,6) DEFAULT 0,
    ttft_ms          INT DEFAULT 0,
    total_latency_ms INT DEFAULT 0,
    status_code      INT DEFAULT 0,
    error_type       VARCHAR(32),
    is_cache_hit     BOOLEAN DEFAULT FALSE,
    created_at       TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_request_log_tenant ON request_log(tenant_id);
CREATE INDEX idx_request_log_created ON request_log(created_at);

-- 初始化数据：默认租户 + API Key + OpenAI Provider + 模型
INSERT INTO tenant (name, email, tier, rate_limit_rpm) VALUES
    ('default', 'admin@example.com', 'pro', 120);

-- 默认 API Key: sk-test-key-for-development-only-do-not-use-in-prod
-- SHA-256('sk-test-key-for-development-only-do-not-use-in-prod')
INSERT INTO api_key (tenant_id, key_hash, key_prefix, name, rate_limit_rpm) VALUES
    (1, 'ef6e6623b1761b1e5949c5e59cd38652cdbaf69d3b3cc965611a6c2b434aacd2', 'sk-test-k', 'dev-key', 120);

INSERT INTO provider (id, name, base_url, auth_config, openai_compat) VALUES
    ('openai', 'OpenAI', 'https://api.openai.com', '{"api_key": "sk-your-openai-key"}', TRUE);

INSERT INTO model (id, provider_id, display_name, category, context_window, max_output, input_price, output_price, capabilities) VALUES
    ('gpt-4o', 'openai', 'GPT-4o', 'chat', 128000, 16384, 2.50, 10.00, '{"vision": true, "function_calling": true}'),
    ('gpt-4o-mini', 'openai', 'GPT-4o Mini', 'chat', 128000, 16384, 0.15, 0.60, '{"vision": true, "function_calling": true}');
