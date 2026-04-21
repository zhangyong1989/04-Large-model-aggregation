-- Rollback Phase 3: 成本管控 + 计费

ALTER TABLE request_log DROP COLUMN IF EXISTS revenue;
ALTER TABLE request_log DROP COLUMN IF EXISTS is_fallback;
ALTER TABLE request_log DROP COLUMN IF EXISTS fallback_from;
ALTER TABLE request_log DROP COLUMN IF EXISTS user_agent;
ALTER TABLE request_log DROP COLUMN IF EXISTS client_ip;

DROP TABLE IF EXISTS billing_monthly;
DROP TABLE IF EXISTS tenant_budget;
