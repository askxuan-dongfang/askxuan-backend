CREATE TABLE IF NOT EXISTS `askxuan_message`.`web_push_subscription` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` VARCHAR(32) NOT NULL,
  `audience` VARCHAR(16) NOT NULL,
  `endpoint_hash` BINARY(32) NOT NULL,
  `endpoint` VARCHAR(2048) NOT NULL,
  `p256dh` VARCHAR(128) NOT NULL,
  `auth` VARCHAR(32) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_endpoint` (`endpoint_hash`),
  KEY `idx_web_push_user` (`user_id`),
  KEY `idx_web_push_audience` (`audience`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `askxuan_message`.`event_outbox` LIKE `askxuan_booking`.`event_outbox`;
