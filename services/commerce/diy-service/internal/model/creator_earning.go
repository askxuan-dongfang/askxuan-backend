package model

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/askxuan/common/mqoutbox"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

const CreatorEarningStatusPending = "pending"

type CreatorEarningModel interface {
	RecordPaymentSuccess(ctx context.Context, orderNo, paymentNo string) error
}

type creatorEarningModel struct {
	conn sqlx.SqlConn
}

func NewCreatorEarningModel(conn sqlx.SqlConn) CreatorEarningModel {
	return &creatorEarningModel{conn: conn}
}

func (m *creatorEarningModel) RecordPaymentSuccess(ctx context.Context, orderNo, paymentNo string) error {
	return m.conn.TransactCtx(ctx, func(ctx context.Context, session sqlx.Session) error {
		var order DiyOrder
		query := `SELECT ` + diyOrderRows + ` FROM diy_order WHERE order_no=? FOR UPDATE`
		if err := session.QueryRowCtx(ctx, &order, query, orderNo); err != nil {
			if errors.Is(err, sqlx.ErrNotFound) {
				return nil
			}
			return err
		}
		if order.PaymentStatus == "refunded" || order.PaymentStatus == "refunding" {
			return nil
		}
		if order.Status == DiyStatusCancelled {
			return enqueueCancelledRefund(ctx, session, order)
		}
		if _, err := session.ExecCtx(ctx, `UPDATE diy_order SET payment_status='success',update_time=CURRENT_TIMESTAMP WHERE id=? AND payment_status<>'success'`, order.Id); err != nil {
			return err
		}
		if order.Source != "design_square" || order.DesignId == 0 || order.CreatorId == "" {
			return nil
		}
		// Attributed publications use creator_reward, not the old share-rate ledger.
		if publicationID, designID := publicationSnapshotForReward(order.DesignSnapshot); publicationID > 0 && designID > 0 {
			return nil
		}
		earningAmount := roundMoney(order.MaterialFee * order.CreatorShareRate)
		_, err := session.ExecCtx(ctx, `INSERT IGNORE INTO diy_creator_earning(earning_no,order_id,order_no,design_id,creator_id,payment_no,base_amount,share_rate,earning_amount,status) VALUES(?,?,?,?,?,?,?,?,?,?)`,
			earningNo(order.Id), order.Id, order.OrderNo, order.DesignId, order.CreatorId, paymentNo, order.MaterialFee, order.CreatorShareRate, earningAmount, CreatorEarningStatusPending)
		return err
	})
}

func enqueueCancelledRefund(ctx context.Context, session sqlx.Session, order DiyOrder) error {
	body, err := json.Marshal(map[string]interface{}{"orderNo": order.OrderNo, "orderType": "diy_order", "orderId": order.Id, "amount": order.TotalFee, "amountBasis": "original_full", "reason": "定制订单审核未通过，原路退款", "returnNo": "DIY-" + order.OrderNo})
	if err != nil {
		return err
	}
	if err := mqoutbox.Enqueue(ctx, session, "diy:refund:"+order.OrderNo, "diy_order", order.OrderNo, "refund.request", "order.events", "", string(body)); err != nil {
		return err
	}
	_, err = session.ExecCtx(ctx, `UPDATE diy_order SET payment_status='refunding',update_time=NOW() WHERE id=? AND payment_status<>'refunded'`, order.Id)
	return err
}
