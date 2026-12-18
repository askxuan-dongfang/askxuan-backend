-- No conversation text or private input snapshots are copied into this queue.
CREATE TABLE IF NOT EXISTS askxuan_ai.ai_assistant_feedback (
 id BIGINT AUTO_INCREMENT PRIMARY KEY,
 message_id BIGINT NULL,
 run_id BIGINT NOT NULL DEFAULT 0,
 debug_id VARCHAR(36) NOT NULL DEFAULT '',
 skill_code VARCHAR(64) NOT NULL DEFAULT '',
 category VARCHAR(24) NOT NULL,
 note VARCHAR(600) NOT NULL DEFAULT '',
 status VARCHAR(16) NOT NULL DEFAULT 'open',
 resolution VARCHAR(600) NOT NULL DEFAULT '',
 handled_by VARCHAR(64) NOT NULL DEFAULT '',
 created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
 updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
 UNIQUE KEY feedback_message(message_id),
 KEY feedback_status(status,id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
