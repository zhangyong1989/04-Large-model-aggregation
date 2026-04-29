-- 007: 安全控制模块增强 Phase S1
-- 审计日志表扩展字段

ALTER TABLE audit_log ADD COLUMN source VARCHAR(16) DEFAULT 'admin';
ALTER TABLE audit_log ADD COLUMN severity VARCHAR(8) DEFAULT 'info';
ALTER TABLE audit_log ADD COLUMN tenant_id BIGINT;
ALTER TABLE audit_log ADD COLUMN metadata JSONB;

CREATE INDEX IF NOT EXISTS idx_audit_log_source ON audit_log(source);
CREATE INDEX IF NOT EXISTS idx_audit_log_tenant ON audit_log(tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_log_severity ON audit_log(severity);
