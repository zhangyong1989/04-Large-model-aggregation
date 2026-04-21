-- Phase 5: 语义缓存 (pgvector) + RBAC + Prompt 审核 + Webhook

-- ============================================================
-- 0. 启用 pgvector 扩展
-- ============================================================
CREATE EXTENSION IF NOT EXISTS vector;

-- ============================================================
-- 1. 语义缓存表
-- ============================================================
CREATE TABLE IF NOT EXISTS semantic_cache (
    id              BIGSERIAL PRIMARY KEY,
    model           VARCHAR(64) NOT NULL,
    prompt_hash     VARCHAR(64) NOT NULL,          -- SHA256 of normalized prompt
    prompt_text     TEXT NOT NULL,                  -- 原始 prompt (用于调试)
    embedding       vector(1536),                  -- OpenAI text-embedding-3-small 维度
    response_body   TEXT NOT NULL,                  -- JSON encoded response
    token_count     INT DEFAULT 0,
    hit_count       INT DEFAULT 0,
    ttl_expires_at  TIMESTAMPTZ NOT NULL,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_semantic_cache_hash ON semantic_cache(prompt_hash);
CREATE INDEX idx_semantic_cache_model ON semantic_cache(model);
CREATE INDEX idx_semantic_cache_ttl ON semantic_cache(ttl_expires_at);
-- pgvector 索引 (ivfflat for approximate search)
CREATE INDEX idx_semantic_cache_embedding ON semantic_cache
    USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100);

-- ============================================================
-- 2. 管理员用户表 (RBAC)
-- ============================================================
CREATE TABLE IF NOT EXISTS admin_user (
    id              BIGSERIAL PRIMARY KEY,
    username        VARCHAR(64) NOT NULL UNIQUE,
    password_hash   VARCHAR(256) NOT NULL,
    display_name    VARCHAR(128),
    role            VARCHAR(16) NOT NULL DEFAULT 'viewer',  -- super_admin / admin / operator / viewer
    status          SMALLINT DEFAULT 1,                     -- 1=active, 0=disabled
    last_login_at   TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

-- 默认超管账号 (密码: admin123, bcrypt hash)
INSERT INTO admin_user (username, password_hash, display_name, role) VALUES
    ('admin', '$2a$10$Xh7kjA4SwcDFuTnsQnTdwOruD6dLoAsR80BJ87.H/m101MGunGD7K', '超级管理员', 'super_admin')
ON CONFLICT (username) DO NOTHING;

-- ============================================================
-- 3. 内容过滤规则表
-- ============================================================
CREATE TABLE IF NOT EXISTS content_filter_rule (
    id              BIGSERIAL PRIMARY KEY,
    name            VARCHAR(128) NOT NULL,
    rule_type       VARCHAR(16) NOT NULL DEFAULT 'keyword',  -- keyword / regex / model
    pattern         TEXT NOT NULL,                            -- 匹配模式
    action          VARCHAR(16) NOT NULL DEFAULT 'block',    -- block / log / warn
    severity        VARCHAR(16) DEFAULT 'medium',            -- low / medium / high / critical
    enabled         BOOLEAN DEFAULT TRUE,
    hit_count       INT DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

-- 默认规则
INSERT INTO content_filter_rule (name, rule_type, pattern, action, severity) VALUES
    ('敏感个人信息', 'regex', '\b\d{3}-\d{2}-\d{4}\b', 'log', 'high'),
    ('信用卡号', 'regex', '\b\d{4}[\s-]?\d{4}[\s-]?\d{4}[\s-]?\d{4}\b', 'block', 'critical'),
    ('API密钥泄露', 'regex', '\b(sk-|AKIA|AIza)[a-zA-Z0-9]{20,}\b', 'block', 'critical')
ON CONFLICT DO NOTHING;

-- ============================================================
-- 4. Webhook 配置表
-- ============================================================
CREATE TABLE IF NOT EXISTS webhook_config (
    id              BIGSERIAL PRIMARY KEY,
    name            VARCHAR(128) NOT NULL,
    url             TEXT NOT NULL,
    events          VARCHAR(256) NOT NULL DEFAULT 'alert',  -- alert,billing,error (逗号分隔)
    secret          VARCHAR(256),                           -- HMAC 签名密钥
    enabled         BOOLEAN DEFAULT TRUE,
    last_triggered  TIMESTAMPTZ,
    failure_count   INT DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

-- ============================================================
-- 5. 审计日志表
-- ============================================================
CREATE TABLE IF NOT EXISTS audit_log (
    id              BIGSERIAL PRIMARY KEY,
    admin_user_id   BIGINT,
    action          VARCHAR(64) NOT NULL,          -- login, create_tenant, update_model, etc.
    resource_type   VARCHAR(32),                   -- tenant, model, provider, alert, etc.
    resource_id     VARCHAR(64),
    detail          TEXT,                           -- JSON details
    ip_address      VARCHAR(45),
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_audit_log_user ON audit_log(admin_user_id);
CREATE INDEX idx_audit_log_action ON audit_log(action);
CREATE INDEX idx_audit_log_created ON audit_log(created_at);
