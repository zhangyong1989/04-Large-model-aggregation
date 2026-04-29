-- 007: Rollback security S1

DROP INDEX IF EXISTS idx_audit_log_severity;
DROP INDEX IF EXISTS idx_audit_log_tenant;
DROP INDEX IF EXISTS idx_audit_log_source;

ALTER TABLE audit_log DROP COLUMN IF EXISTS metadata;
ALTER TABLE audit_log DROP COLUMN IF EXISTS tenant_id;
ALTER TABLE audit_log DROP COLUMN IF EXISTS severity;
ALTER TABLE audit_log DROP COLUMN IF EXISTS source;
