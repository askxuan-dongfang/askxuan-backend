-- The payment service alone debits the existing points ledger.
-- It can issue a credit but cannot alter the AI policy or bind a message.
GRANT SELECT (id,point_price) ON askxuan_ai.ai_quota_policy TO 'payment_user'@'%';
GRANT SELECT (user_id,request_key,message_id), INSERT (user_id,request_key,reference_no,points)
 ON askxuan_ai.ai_question_credit TO 'payment_user'@'%';
