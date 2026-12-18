-- New garden orders carry their own channel and sharing preferences.
-- No existing order is enrolled, shared, or converted to a card purchase.
CREATE TABLE IF NOT EXISTS askxuan_payment.garden_exhibit (
  order_no VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL PRIMARY KEY,
  public_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL UNIQUE,
  mode VARCHAR(16) CHARACTER SET ascii NOT NULL,
  site SMALLINT UNSIGNED NOT NULL,
  visibility VARCHAR(10) CHARACTER SET ascii NOT NULL DEFAULT 'private',
  reminders TINYINT NOT NULL DEFAULT 0,
  KEY garden_by_site(site,mode,visibility,order_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS askxuan_payment.garden_incense (
  order_no VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  visitor VARCHAR(64) NOT NULL,
  visited_on DATE NOT NULL,
  PRIMARY KEY (order_no,visitor,visited_on)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
