-- Apply after 20260915_email_identity.sql. Preserve names, first-login state and any active cooldown on repeat runs.
USE askxuan_auth;
SET @ddl=IF(EXISTS(SELECT 1 FROM information_schema.columns
    WHERE table_schema=DATABASE() AND table_name='auth_identity' AND column_name='username_changed_at'),
    'SELECT 1', 'ALTER TABLE auth_identity ADD COLUMN username_changed_at DATETIME NULL COMMENT ''上次成功修改用户名的 UTC 时间''');
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @ddl=IF(EXISTS(SELECT 1 FROM information_schema.columns
    WHERE table_schema=DATABASE() AND table_name='auth_identity' AND column_name='nickname_pending'),
    'SELECT 1', 'ALTER TABLE auth_identity ADD COLUMN nickname_pending TINYINT(1) NOT NULL DEFAULT 0 COMMENT ''首次登录提示设置昵称''');
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Legacy master logins have an admin_account row but no verified email identity.
SET @ddl=IF(EXISTS(SELECT 1 FROM information_schema.columns
    WHERE table_schema=DATABASE() AND table_name='admin_account' AND column_name='username_changed_at'),
    'SELECT 1', 'ALTER TABLE admin_account ADD COLUMN username_changed_at DATETIME NULL COMMENT ''上次成功修改用户名的 UTC 时间''');
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
