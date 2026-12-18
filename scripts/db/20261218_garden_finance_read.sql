-- Apply after stripe_checkout and the standard finance service account exist.
GRANT SELECT (payment_id, live_mode) ON askxuan_payment.stripe_checkout TO 'finance_user'@'%';
