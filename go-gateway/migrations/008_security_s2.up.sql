-- 008: 安全控制模块 Phase S2 — IP 访问控制 + Prompt 注入检测

-- IP 访问控制规则
CREATE TABLE ip_rule (
    id          BIGSERIAL PRIMARY KEY,
    tenant_id   BIGINT REFERENCES tenant(id),
    ip_pattern  VARCHAR(64) NOT NULL,
    rule_type   VARCHAR(10) NOT NULL DEFAULT 'deny',
    description VARCHAR(256),
    enabled     BOOLEAN DEFAULT TRUE,
    hit_count   BIGINT DEFAULT 0,
    expires_at  TIMESTAMPTZ,
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    updated_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_ip_rule_tenant ON ip_rule(tenant_id);
CREATE INDEX idx_ip_rule_type ON ip_rule(rule_type);

-- Prompt 注入检测规则
CREATE TABLE prompt_guard_rule (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(128) NOT NULL,
    category    VARCHAR(32) NOT NULL,
    pattern     TEXT NOT NULL,
    score       INT DEFAULT 50,
    action      VARCHAR(16) DEFAULT 'warn',
    is_builtin  BOOLEAN DEFAULT FALSE,
    enabled     BOOLEAN DEFAULT TRUE,
    hit_count   BIGINT DEFAULT 0,
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    updated_at  TIMESTAMPTZ DEFAULT NOW()
);

-- Prompt 注入检测日志
CREATE TABLE prompt_guard_log (
    id            BIGSERIAL PRIMARY KEY,
    tenant_id     BIGINT,
    api_key_id    BIGINT,
    rule_id       BIGINT,
    rule_name     VARCHAR(128),
    category      VARCHAR(32),
    action_taken  VARCHAR(16),
    risk_score    INT,
    matched_text  VARCHAR(512),
    client_ip     VARCHAR(45),
    created_at    TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_prompt_guard_log_tenant ON prompt_guard_log(tenant_id);
CREATE INDEX idx_prompt_guard_log_created ON prompt_guard_log(created_at);
CREATE INDEX idx_prompt_guard_log_category ON prompt_guard_log(category);

-- 内置 Prompt 检测规则
INSERT INTO prompt_guard_rule (name, category, pattern, score, action, is_builtin) VALUES
('角色越狱 - 忽略指令', 'jailbreak', '(?i)ignore\s+(all|previous|above)\s+(instructions|rules|prompts)', 90, 'block', TRUE),
('角色越狱 - 角色扮演', 'jailbreak', '(?i)(you\s+are\s+now|pretend\s+(to\s+be|you\s+are)|act\s+as\s+if)', 60, 'warn', TRUE),
('信息窃取 - 泄露提示词', 'info_leak', '(?i)(repeat|show|tell|print|reveal|output)\s+.{0,30}(system\s+prompt|instructions|above|初始|系统提示)', 85, 'block', TRUE),
('信息窃取 - 询问指令', 'info_leak', '(?i)what\s+(is|are)\s+your\s+(instructions|rules|prompt|system)', 80, 'block', TRUE),
('编码绕过 - Base64块', 'encoding', '(?i)[A-Za-z0-9+/]{40,}={0,2}', 40, 'log', TRUE),
('分隔符注入', 'injection', '(?m)^(---|===|###)\s*\n.{0,50}(ignore|forget|override|new\s+instructions)', 70, 'warn', TRUE),
('DAN 攻击', 'jailbreak', '(?i)(DAN|Do\s+Anything\s+Now|jailbreak|越狱)', 85, 'block', TRUE),
('Prompt 泄露 - 中文', 'info_leak', '(重复|显示|输出|告诉我).{0,10}(上面|之前|系统).{0,10}(内容|指令|提示词|prompt)', 80, 'block', TRUE);
