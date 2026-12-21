-- Explicitly linked customer identities only. No linkage by matching legacy emails.
CREATE TABLE IF NOT EXISTS askxuan_auth.google_customer_identity (
  subject VARCHAR(255) CHARACTER SET ascii COLLATE ascii_bin NOT NULL PRIMARY KEY,
  user_id BIGINT NOT NULL UNIQUE,
  linked_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB;
