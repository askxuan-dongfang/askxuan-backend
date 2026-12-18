-- Private, platform-only simulator products. All amounts are integer CNY fen.
CREATE TABLE IF NOT EXISTS askxuan_payment.garden_order (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  order_no VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL UNIQUE,
  user_id VARCHAR(64) NOT NULL,
  request_id VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  site SMALLINT UNSIGNED NOT NULL,
  hall SMALLINT UNSIGNED NOT NULL,
  sku VARCHAR(40) NOT NULL,
  title VARCHAR(64) NOT NULL,
  category VARCHAR(24) NOT NULL,
  amount_cents INT UNSIGNED NOT NULL,
  days INT UNSIGNED NOT NULL,
  details JSON NOT NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'pending',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  paid_at DATETIME NULL,
  valid_until DATETIME NULL,
  equipped TINYINT NOT NULL DEFAULT 0,
  owned_sku VARCHAR(40) GENERATED ALWAYS AS
    (IF(category IN ('outfit','beads','wood') AND status IN ('pending','paid'),sku,NULL)) STORED,
  UNIQUE KEY garden_request(user_id,request_id),
  UNIQUE KEY garden_ownership(user_id,owned_sku),
  KEY garden_history(user_id,id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
