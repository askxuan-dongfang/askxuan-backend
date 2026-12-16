-- A saved calculation can precede any chat or paid report. Report bookmarks
-- keep only the reference so a revoked entitlement cannot expose old content.
CREATE TABLE IF NOT EXISTS askxuan_ai.ai_chart_snapshot (
 id BIGINT PRIMARY KEY AUTO_INCREMENT,
 user_id VARCHAR(64) NOT NULL,
 request_key VARCHAR(80) NOT NULL,
 skill_code VARCHAR(48) NOT NULL,
 title VARCHAR(100) NOT NULL,
 origin VARCHAR(16) NOT NULL,
 source_id BIGINT NOT NULL DEFAULT 0,
 blocks JSON NOT NULL,
 created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
 UNIQUE KEY owner_request (user_id,request_key),
 KEY owner_history (user_id,id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
