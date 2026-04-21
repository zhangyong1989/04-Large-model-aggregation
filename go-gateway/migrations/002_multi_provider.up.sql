-- Phase 2: 多供应商 + 智能路由

-- 新增 Anthropic (Claude) Provider
INSERT INTO provider (id, name, base_url, auth_config, openai_compat, priority, status) VALUES
    ('anthropic', 'Anthropic', 'https://api.anthropic.com', '{"api_key": "sk-your-anthropic-key"}', FALSE, 90, 1)
ON CONFLICT (id) DO NOTHING;

-- 新增 Google (Gemini) Provider
INSERT INTO provider (id, name, base_url, auth_config, openai_compat, priority, status) VALUES
    ('google', 'Google', 'https://generativelanguage.googleapis.com', '{"api_key": "your-gemini-api-key"}', FALSE, 80, 1)
ON CONFLICT (id) DO NOTHING;

-- 新增 DeepSeek Provider
INSERT INTO provider (id, name, base_url, auth_config, openai_compat, priority, status) VALUES
    ('deepseek', 'DeepSeek', 'https://api.deepseek.com', '{"api_key": "sk-your-deepseek-key"}', TRUE, 70, 1)
ON CONFLICT (id) DO NOTHING;

-- Claude 模型
INSERT INTO model (id, provider_id, display_name, category, context_window, max_output, input_price, output_price, capabilities, rpm_limit, tpm_limit, quality_score, status) VALUES
    ('claude-sonnet-4-20250514', 'anthropic', 'Claude Sonnet 4', 'chat', 200000, 8192, 3.00, 15.00, '{"vision": true, "function_calling": true, "json_mode": true}', 500, 400000, 0.92, 1),
    ('claude-3-5-haiku-20241022', 'anthropic', 'Claude 3.5 Haiku', 'chat', 200000, 8192, 0.25, 1.25, '{"vision": true, "function_calling": true, "json_mode": true}', 1000, 800000, 0.78, 1),
    ('claude-3-opus-20240229', 'anthropic', 'Claude 3 Opus', 'chat', 200000, 4096, 15.00, 75.00, '{"vision": true, "function_calling": true, "json_mode": true}', 200, 200000, 0.95, 1)
ON CONFLICT (id) DO NOTHING;

-- Gemini 模型（已更新为 2025 年可用版本）
INSERT INTO model (id, provider_id, display_name, category, context_window, max_output, input_price, output_price, capabilities, rpm_limit, tpm_limit, quality_score, status) VALUES
    ('gemini-2.5-pro', 'google', 'Gemini 2.5 Pro', 'chat', 1048576, 65536, 1.25, 10.00, '{"vision": true, "function_calling": true, "json_mode": true}', 360, 2000000, 0.92, 1),
    ('gemini-2.5-flash', 'google', 'Gemini 2.5 Flash', 'chat', 1048576, 65536, 0.15, 0.60, '{"vision": true, "function_calling": true, "json_mode": true}', 1000, 4000000, 0.85, 1),
    ('gemini-2.0-flash', 'google', 'Gemini 2.0 Flash', 'chat', 1048576, 8192, 0.10, 0.40, '{"vision": true, "function_calling": true, "json_mode": true}', 1000, 4000000, 0.82, 1)
ON CONFLICT (id) DO NOTHING;

-- DeepSeek 模型
INSERT INTO model (id, provider_id, display_name, category, context_window, max_output, input_price, output_price, capabilities, rpm_limit, tpm_limit, quality_score, status) VALUES
    ('deepseek-chat', 'deepseek', 'DeepSeek Chat', 'chat', 128000, 8192, 0.14, 0.28, '{"function_calling": true, "json_mode": true}', 500, 500000, 0.80, 1),
    ('deepseek-reasoner', 'deepseek', 'DeepSeek Reasoner', 'chat', 128000, 8192, 0.55, 2.19, '{"function_calling": true}', 300, 300000, 0.85, 1)
ON CONFLICT (id) DO NOTHING;

-- 更新已有模型的 quality_score
UPDATE model SET quality_score = 0.90 WHERE id = 'gpt-4o' AND quality_score = 0.8;
UPDATE model SET quality_score = 0.75 WHERE id = 'gpt-4o-mini' AND quality_score = 0.8;
