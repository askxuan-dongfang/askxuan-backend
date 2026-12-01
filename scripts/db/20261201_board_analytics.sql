-- After the balance wallet and user consumption read-grant migrations.
CREATE TABLE IF NOT EXISTS askxuan_user.board_activity (
  actor VARCHAR(48) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  client ENUM('h5','ios') NOT NULL,
  id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  board ENUM('platform','wish','diy','shop','ai','points') NOT NULL,
  action ENUM('visit','show','click','design','save','product','cart') NOT NULL,
  placement ENUM('','home','banner','navigation') NOT NULL DEFAULT '',
  occurred_at DATETIME(6) NOT NULL,
  duration_ms INT UNSIGNED NOT NULL DEFAULT 0,
  PRIMARY KEY (actor,client,id),
  KEY board_activity_time (occurred_at,client),
  KEY board_activity_person (actor,action,occurred_at)
) ENGINE=InnoDB;

CREATE OR REPLACE SQL SECURITY DEFINER VIEW askxuan_payment.board_callback_time AS
SELECT payment_id, MIN(create_time) AS paid_at
FROM askxuan_payment.payment_log
WHERE action='callback' AND response='success'
GROUP BY payment_id;

GRANT SELECT(payment_no) ON askxuan_payment.payment TO 'user_user'@'%';
GRANT SELECT ON askxuan_payment.board_callback_time TO 'user_user'@'%';
GRANT SELECT(event_key,kind,created_at) ON askxuan_payment.wallet_ledger TO 'user_user'@'%';
GRANT SELECT(user_id,booking_no,create_time) ON askxuan_booking.booking TO 'user_user'@'%';
GRANT SELECT(booking_id,to_status,create_time) ON askxuan_booking.booking_status_log TO 'user_user'@'%';
GRANT SELECT(user_id,create_time) ON askxuan_booking.consultation_order TO 'user_user'@'%';
GRANT SELECT(user_id,session_id,status,latency_ms,create_time) ON askxuan_ai.ai_usage_log TO 'user_user'@'%';
GRANT SELECT(user_id,campaign_id,created_at) ON askxuan_marketing.reward_entry TO 'user_user'@'%';
GRANT SELECT(user_id,status,created_at) ON askxuan_payment.points_order TO 'user_user'@'%';
