-- AI chat limits use separate counters from deterministic chart calculations.
-- Budget prices are internal RMB estimates per million tokens, not invoice rates.
CREATE TABLE IF NOT EXISTS askxuan_ai.ai_quota_policy (
 id TINYINT PRIMARY KEY, revision BIGINT NOT NULL DEFAULT 1,
 free_daily INT NOT NULL DEFAULT 5, member_daily INT NOT NULL DEFAULT 30,
 report_gift INT NOT NULL DEFAULT 5, chat_minute INT NOT NULL DEFAULT 12,
 chart_minute INT NOT NULL DEFAULT 12, budget_cents BIGINT NOT NULL DEFAULT 0,
 warning_percent INT NOT NULL DEFAULT 80, scope_filter TINYINT NOT NULL DEFAULT 1,
 input_rate DECIMAL(12,4) NOT NULL DEFAULT 1, output_rate DECIMAL(12,4) NOT NULL DEFAULT 2,
 updated_by VARCHAR(64) NOT NULL DEFAULT '', updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
INSERT IGNORE INTO askxuan_ai.ai_quota_policy(id) VALUES(1);
CREATE TABLE IF NOT EXISTS askxuan_ai.ai_quota_member (
 user_id VARCHAR(64) PRIMARY KEY, expires_at BIGINT NOT NULL, updated_by VARCHAR(64) NOT NULL,
 updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP, KEY active_members(expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
CREATE TABLE IF NOT EXISTS askxuan_ai.ai_quota_spend (
 day_key INT NOT NULL, user_id VARCHAR(64) NOT NULL, purpose VARCHAR(16) NOT NULL, model VARCHAR(128) NOT NULL,
 attempts BIGINT NOT NULL DEFAULT 0, prompt_tokens BIGINT NOT NULL DEFAULT 0, completion_tokens BIGINT NOT NULL DEFAULT 0,
 cost_micros BIGINT NOT NULL DEFAULT 0, unmetered BIGINT NOT NULL DEFAULT 0,
 PRIMARY KEY(day_key,user_id,purpose,model)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
