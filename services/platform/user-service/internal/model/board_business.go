package model

import (
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// Balance debits and successful gateway callbacks both preserve the original payment time after refunds.
const boardPayments = `WITH paid AS (
	SELECT p.user_id,p.order_type,p.order_no,
		CASE p.order_type WHEN 'diy_order' THEN 'diy' WHEN 'shop_order' THEN 'shop'
			WHEN 'ai_report' THEN 'ai' ELSE 'wish' END AS board,
		MIN(CASE WHEN p.channel='balance' THEN w.created_at ELSE c.paid_at END) AS paid_at
	FROM askxuan_payment.payment p
	LEFT JOIN askxuan_payment.wallet_ledger w ON p.channel='balance' AND w.kind='payment'
		AND w.event_key COLLATE utf8mb4_bin=CONCAT('pay:',p.payment_no) COLLATE utf8mb4_bin
	LEFT JOIN askxuan_payment.board_callback_time c ON c.payment_id=p.id
	LEFT JOIN (SELECT payment_id,SUM(amount) amount FROM askxuan_payment.refund
		WHERE status='success' GROUP BY payment_id) r ON r.payment_id=p.id
	WHERE p.order_type IN ('booking','consultation','diy_order','shop_order','ai_report')
		AND p.channel IN ('balance','alipay','wechat') AND p.status IN ('success','refunding')
		AND p.order_no<>'' AND p.order_no NOT LIKE 'EXO-%' AND p.amount>COALESCE(r.amount,0)
	GROUP BY p.user_id,p.order_type,p.order_no
)`

const boardAIWhere = `session_id>0 AND status='completed'`

const boardBusinessSource = boardPayments + `,
	board_actions AS (
		SELECT CAST(user_id AS UNSIGNED) user_id,board,'paid' action,paid_at at,0 duration_ms,0 campaign FROM paid
			WHERE paid_at>=? AND paid_at<?
		UNION ALL
		SELECT b.user_id,'wish','request',b.create_time,0,0 FROM askxuan_booking.booking b
			WHERE b.create_time>=? AND b.create_time<? AND b.booking_no NOT LIKE 'EXO-%'
		UNION ALL
		SELECT CAST(user_id AS UNSIGNED),'wish','request',create_time,0,0 FROM askxuan_booking.consultation_order
			WHERE create_time>=? AND create_time<?
		UNION ALL
		SELECT b.user_id,'wish','fulfilled',s.create_time,0,0
			FROM askxuan_booking.booking_status_log s JOIN askxuan_booking.booking b ON b.booking_no=s.booking_id
			WHERE s.to_status='completed' AND s.create_time>=? AND s.create_time<? AND b.booking_no NOT LIKE 'EXO-%'
		UNION ALL
		SELECT CAST(user_id AS UNSIGNED),'ai','ask',create_time,latency_ms,0 FROM askxuan_ai.ai_usage_log
			WHERE ` + boardAIWhere + ` AND create_time>=? AND create_time<?
		UNION ALL
		SELECT CAST(user_id AS UNSIGNED),'points','participate',
			DATE_ADD('1970-01-01 08:00:00',INTERVAL created_at SECOND),0,campaign_id FROM askxuan_marketing.reward_entry
			WHERE created_at>=? AND created_at<?
		UNION ALL
		SELECT CAST(user_id AS UNSIGNED),'points','participate',created_at,0,0 FROM askxuan_payment.points_order
			WHERE status IN ('pending','shipped','completed') AND created_at>=? AND created_at<?
	)`

func boardBusinessArgs(start, end time.Time) []any {
	from, to := start.Format(boardDateTime), end.Format(boardDateTime)
	return []any{from, to, from, to, from, to, from, to, from, to, start.Unix(), end.Unix(), from, to}
}

func boardBusinessEvents(ctx context.Context, db sqlx.SqlConn, start, end time.Time) ([]reportEvent, error) {
	var rows []reportEvent
	err := db.QueryRowsPartialCtx(ctx, &rows, boardBusinessSource+`
		SELECT CONCAT('u:',user_id) actor,board,action,DATE_FORMAT(at,`+sqlActivityTime+`) event_time,duration_ms,campaign
		FROM board_actions WHERE user_id>0`, boardBusinessArgs(start, end)...)
	return rows, err
}

type BoardBusinessStat struct {
	Board   string `json:"board" db:"board"`
	Action  string `json:"action" db:"action"`
	Users   int    `json:"users" db:"users"`
	Records int    `json:"records" db:"records"`
}

type BoardBusiness struct {
	From string              `json:"from"`
	To   string              `json:"to"`
	Rows []BoardBusinessStat `json:"rows"`
}

func readBoardBusiness(ctx context.Context, db sqlx.SqlConn, start, end time.Time) (BoardBusiness, error) {
	out := BoardBusiness{
		From: start.Format(boardDate),
		To:   end.AddDate(0, 0, -1).Format(boardDate),
		Rows: make([]BoardBusinessStat, 0),
	}
	err := db.QueryRowsCtx(ctx, &out.Rows, boardBusinessSource+`
		SELECT board,action,COUNT(DISTINCT user_id) users,COUNT(*) records
		FROM board_actions WHERE user_id>0 GROUP BY board,action ORDER BY board,action`,
		boardBusinessArgs(start, end)...)
	return out, err
}

func boardRepurchases(ctx context.Context, db sqlx.SqlConn, start, end time.Time) (map[string]BoardRate, error) {
	var rows []struct {
		Board string `db:"board"`
		BoardRate
	}
	err := db.QueryRowsCtx(ctx, &rows, boardPayments+`,
	first_paid AS (
		SELECT user_id,board,MIN(paid_at) AS first_at
		FROM paid GROUP BY user_id,board
		HAVING COUNT(paid_at)=COUNT(*) AND first_at>=? AND first_at<?
	)
	SELECT f.board,COUNT(*) total,SUM(EXISTS (
		SELECT 1 FROM paid p WHERE p.user_id=f.user_id AND p.board=f.board
		AND p.paid_at>=f.first_at AND p.paid_at<=f.first_at+INTERVAL 30 DAY
		GROUP BY p.user_id HAVING COUNT(*)>=2
	)) matched
	FROM first_paid f GROUP BY f.board`, start.Format(boardDateTime), end.Format(boardDateTime))
	out := make(map[string]BoardRate, len(rows))
	for _, row := range rows {
		out[row.Board] = row.BoardRate
	}
	return out, err
}

func boardAskAgain(ctx context.Context, db sqlx.SqlConn, start, end time.Time) (BoardRate, error) {
	var rate BoardRate
	err := db.QueryRowCtx(ctx, &rate, `WITH first_ask AS (
		SELECT user_id,DATE(MIN(create_time)) AS first_day FROM askxuan_ai.ai_usage_log
		WHERE `+boardAIWhere+` AND create_time<? GROUP BY user_id HAVING first_day>=?
	) SELECT COUNT(*) total,COALESCE(SUM(EXISTS (
		SELECT 1 FROM askxuan_ai.ai_usage_log a WHERE a.user_id=f.user_id AND `+boardAIWhere+`
		AND a.create_time>=f.first_day+INTERVAL 1 DAY AND a.create_time<f.first_day+INTERVAL 8 DAY
	)),0) matched FROM first_ask f`, end.Format(boardDateTime), start.Format(boardDate))
	return rate, err
}
