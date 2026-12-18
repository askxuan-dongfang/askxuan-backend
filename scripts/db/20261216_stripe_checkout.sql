CREATE TABLE IF NOT EXISTS askxuan_payment.stripe_checkout (
  payment_id BIGINT NOT NULL PRIMARY KEY,
  live_mode TINYINT NOT NULL,
  session_id VARCHAR(255) CHARACTER SET ascii COLLATE ascii_bin NULL UNIQUE,
  gross_cents BIGINT NOT NULL,
  quote_id VARCHAR(64) NOT NULL DEFAULT '',
  deadline DATETIME NOT NULL,
  next_check_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  refund_id VARCHAR(255) CHARACTER SET ascii COLLATE ascii_bin NULL UNIQUE,
  dispute_status VARCHAR(48) NOT NULL DEFAULT '',
  checked_at DATETIME NULL,
  KEY idx_stripe_check (next_check_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

GRANT SELECT ON askxuan_order.shop_order_item TO 'payment_user'@'%';
GRANT SELECT ON askxuan_diy.diy_order_item TO 'payment_user'@'%';
GRANT SELECT ON askxuan_payment.payment TO 'diy_user'@'%';
GRANT SELECT ON askxuan_payment.refund TO 'finance_user'@'%';
