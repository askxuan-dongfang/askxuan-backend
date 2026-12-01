CREATE TABLE IF NOT EXISTS askxuan_diy.diy_checkout_request (
  user_id VARCHAR(64) NOT NULL,
  request_id VARCHAR(80) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  request_hash CHAR(64) CHARACTER SET ascii NOT NULL,
  response JSON DEFAULT NULL,
  PRIMARY KEY (user_id, request_id)
) ENGINE=InnoDB;
