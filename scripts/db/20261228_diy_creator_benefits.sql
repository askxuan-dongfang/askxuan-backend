-- Run after creator_reward_policy and stripe_checkout, before the new services.
-- Permit the minimum receipt fields for checking live transactions; no write grants.
GRANT SELECT (payment_id,live_mode,session_id,gross_cents,dispute_status)
  ON askxuan_payment.stripe_checkout TO 'diy_user'@'%';
GRANT SELECT (id,enabled,kind,rate_bps,cap_cents,wait_days)
  ON askxuan_diy.creator_reward_policy TO 'payment_user'@'%';
