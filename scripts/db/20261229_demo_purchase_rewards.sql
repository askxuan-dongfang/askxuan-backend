-- New mock checkouts only. No historical backfill or link to spendable accounts.
CREATE TABLE IF NOT EXISTS askxuan_payment.demo_purchase_reward (
  payment_id BIGINT NOT NULL PRIMARY KEY,
  buyer_id VARCHAR(64) NOT NULL,
  paid_cents BIGINT NOT NULL,
  points_every_cents BIGINT NOT NULL,
  points BIGINT NOT NULL,
  creator_id VARCHAR(64) NOT NULL DEFAULT '',
  design_id BIGINT NOT NULL DEFAULT 0,
  publication_id BIGINT NOT NULL DEFAULT 0,
  material_cents BIGINT NOT NULL DEFAULT 0,
  reward_cents BIGINT NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_demo_buyer (buyer_id, payment_id),
  KEY idx_demo_creator (creator_id, design_id, payment_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
