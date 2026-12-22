package model

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// The high-water mark is captured when enabling, never when a notification
// arrives. An unpaid order created before the switch stays on manual review.
const mockReviewKey = "mock_order_auto_review_after_id"

func readReviewWindow(ctx context.Context, db sqlx.Session, lock string) (int64, bool, error) {
	var value string
	err := db.QueryRowCtx(ctx, &value, "SELECT config_value FROM diy_config WHERE config_key=?"+lock, mockReviewKey)
	if errors.Is(err, sqlx.ErrNotFound) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	if value == "off" {
		return 0, false, nil
	}
	raw, ok := strings.CutPrefix(value, "after:")
	id, err := strconv.ParseInt(raw, 10, 64)
	if !ok || err != nil || id < 0 {
		return 0, false, errors.New("invalid mock order review setting")
	}
	return id, true, nil
}

func MockReviewEnabled(ctx context.Context, db sqlx.Session) (bool, error) {
	_, enabled, err := readReviewWindow(ctx, db, "")
	return enabled, err
}

func SetMockReview(ctx context.Context, db sqlx.SqlConn, enabled bool, actor int64) error {
	return db.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		if _, err := tx.ExecCtx(ctx, "INSERT INTO diy_config(config_key,config_value) VALUES(?,'off') ON DUPLICATE KEY UPDATE config_key=config_key", mockReviewKey); err != nil {
			return err
		}
		_, current, err := readReviewWindow(ctx, tx, " FOR UPDATE")
		if err != nil || current == enabled {
			return err
		}
		value := "off"
		if enabled {
			var last int64
			err = tx.QueryRowCtx(ctx, &last, "SELECT id FROM diy_order ORDER BY id DESC LIMIT 1 FOR SHARE")
			if err != nil && !errors.Is(err, sqlx.ErrNotFound) {
				return err
			}
			value = fmt.Sprintf("after:%d", last)
		}
		_, err = tx.ExecCtx(ctx, "UPDATE diy_config SET config_value=?,description=? WHERE config_key=?", value, fmt.Sprintf("模拟手串订单自动审核，操作管理员 %d", actor), mockReviewKey)
		return err
	})
}

// AutoReviewMockOrder runs only after payment settlement. Check the authoritative
// receipt as well as the notification. Any ambiguity leaves the order pending.
func AutoReviewMockOrder(ctx context.Context, db sqlx.SqlConn, orderNo, paymentNo string) (bool, error) {
	if orderNo == "" || paymentNo == "" {
		return false, nil
	}
	var approved bool
	err := db.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		after, enabled, err := readReviewWindow(ctx, tx, " FOR SHARE")
		if err != nil || !enabled {
			return err
		}
		var order DiyOrder
		err = tx.QueryRowCtx(ctx, &order, "SELECT "+diyOrderRows+" FROM diy_order WHERE order_no=? AND id>? AND status='pending_review' AND payment_status='success' FOR UPDATE", orderNo, after)
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if !reviewableSnapshot(&order) {
			return nil
		}
		// A real payment, a second payment or a refund anywhere on this order
		// precludes automatic approval, regardless of the event's channel.
		var receipts []struct {
			ID      int64 `db:"id"`
			Matches int   `db:"matches_receipt"`
		}
		err = tx.QueryRowsCtx(ctx, &receipts, `SELECT id, IF(payment_no=? AND user_id=? AND status='success'
   AND channel='mock' AND trade_no=CONCAT('SIM-',payment_no) AND amount=? AND amount>0,1,0) AS matches_receipt
   FROM askxuan_payment.payment WHERE order_type='diy_order' AND order_no=? FOR SHARE`, paymentNo, order.UserId, order.TotalFee, orderNo)
		if err != nil || len(receipts) != 1 || receipts[0].Matches != 1 {
			return err
		}
		var refunds []int64
		if err = tx.QueryRowsCtx(ctx, &refunds, "SELECT id FROM askxuan_payment.refund WHERE payment_id=? FOR SHARE", receipts[0].ID); err != nil || len(refunds) != 0 {
			return err
		}
		result, err := tx.ExecCtx(ctx, "UPDATE diy_order SET status='in_making',update_time=NOW() WHERE id=? AND status='pending_review' AND payment_status='success'", order.Id)
		if err != nil {
			return err
		}
		rows, err := result.RowsAffected()
		approved = rows == 1
		return err
	})
	return approved && err == nil, err
}

func reviewableSnapshot(order *DiyOrder) bool {
	if order.PriceChanged != 0 || order.AddressId < 1 || order.TotalFee <= 0 || order.BlessFee < 0 {
		return false
	}
	design, _, err := confirmedOrderDesign(order)
	if err != nil {
		return false
	}
	var quote pricingSnapshot
	if json.Unmarshal([]byte(order.PricingSnapshot), &quote) != nil || quote.PriceChanged {
		return false
	}
	if quote.Consecration == nil {
		return design.BlessServiceCode == "" && order.BlessFee == 0
	}
	service, err := orderConsecration(order)
	return err == nil && service.ServiceCode == design.BlessServiceCode
}
