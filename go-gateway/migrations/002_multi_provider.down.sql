-- Rollback Phase 2: 多供应商 + 智能路由

DELETE FROM model WHERE provider_id IN ('anthropic', 'google', 'deepseek');
DELETE FROM provider WHERE id IN ('anthropic', 'google', 'deepseek');

UPDATE model SET quality_score = 0.8 WHERE id IN ('gpt-4o', 'gpt-4o-mini');
