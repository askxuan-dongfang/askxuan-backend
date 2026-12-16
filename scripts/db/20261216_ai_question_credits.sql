-- Apply after 20261216_ai_quota.sql. Retain obsolete membership data for rollback.
SET @add_price = IF(
 (SELECT COUNT(*) FROM information_schema.columns WHERE table_schema='askxuan_ai' AND table_name='ai_quota_policy' AND column_name='point_price')=0,
 'ALTER TABLE askxuan_ai.ai_quota_policy ADD COLUMN point_price INT NOT NULL DEFAULT 1 AFTER free_daily',
 'SELECT 1');
PREPARE add_price FROM @add_price;
EXECUTE add_price;
DEALLOCATE PREPARE add_price;

CREATE TABLE IF NOT EXISTS askxuan_ai.ai_question_credit (
 id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
 user_id VARCHAR(64) NOT NULL,
 request_key CHAR(36) NOT NULL,
 reference_no VARCHAR(64) NOT NULL,
 points INT NOT NULL,
 message_id BIGINT NULL,
 created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
 used_at TIMESTAMP NULL,
 UNIQUE KEY uq_redemption (user_id,request_key),
 UNIQUE KEY uq_reference (reference_no),
 UNIQUE KEY uq_message (message_id),
 KEY available (user_id,message_id,id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
