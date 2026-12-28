package cashier

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/askxuan/common"
	"github.com/askxuan/common/mqoutbox"
	"github.com/askxuan/payment-service/internal/balance"
	"github.com/askxuan/payment-service/internal/growth"
	"github.com/askxuan/payment-service/internal/model"
	"github.com/askxuan/payment-service/internal/points"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"strings"
)

type OrderRequest struct {
	OrderType     string `json:"orderType"`
	OrderNo       string `json:"orderNo"`
	ExpectedCents int64  `json:"expectedCents"`
	Channel       string `json:"channel"`
	QuoteID       string `json:"quoteId"`
	OfferKind     string `json:"offerKind"`
	CouponID      int64  `json:"couponId"`
}
type Store struct {
	DB     sqlx.SqlConn
	Growth *growth.Store
	Mock   bool
	Stripe *Stripe
}
type Quote struct {
	PointsEveryCents int64              `json:"pointsEveryCents,omitempty"`
	Pricing          *growth.PriceQuote `json:"pricing,omitempty"`
	Payment          *model.Payment     `json:"payment,omitempty"`
	Cents            int64              `json:"amountCents"`
	StripeEnabled    bool               `json:"stripeEnabled"`
	MockEnabled      bool               `json:"mockEnabled"`
	Experience       bool               `json:"experience"`
	Pending          string             `json:"pendingPaymentNo,omitempty"`
}
type DIYReceipt struct {
	AmountCents int64 `json:"amountCents"`
	Points      int64 `json:"points"`
}

type CheckoutResult struct {
	SimulatedPoints *int64      `json:"simulatedPoints,omitempty"`
	DIY             *DIYReceipt `json:"diy,omitempty"`
	GardenOrderNo   string      `json:"gardenOrderNo,omitempty"`
	Id              int64       `json:"id"`
	PaymentNo       string      `json:"paymentNo"`
	Status          string      `json:"status"`
	Channel         string      `json:"channel"`
	PayURL          string      `json:"payUrl,omitempty"`
}
type querySession interface {
	QueryRowCtx(context.Context, any, string, ...any) error
}
type order struct {
	User    string `db:"user_id"`
	Cents   int64  `db:"cents"`
	Payable int64  `db:"payable"`
}

func orderSQL(kind string) string {
	switch kind {
	case "garden_order":
		return `SELECT user_id,amount_cents cents,(status='pending') payable FROM garden_order WHERE order_no=?`
	case "shop_order":
		return `SELECT user_id,CAST(ROUND(pay_amount*100) AS SIGNED) cents,(status='pending_payment' AND (payment_expire_time IS NULL OR payment_expire_time>NOW())) payable FROM askxuan_order.shop_order WHERE order_no=?`
	case "diy_order":
		return `SELECT user_id,CAST(ROUND(total_fee*100) AS SIGNED) cents,(status='pending_review' AND payment_status='pending') payable FROM askxuan_diy.diy_order WHERE order_no=?`
	case "booking":
		return `SELECT user_id,CAST(ROUND(total_fee*100) AS SIGNED) cents,(status='pending_payment' AND payment_status='pending' AND payment_expire_time>NOW() AND (slot_reserved=1 OR (slot_code='' AND master_code<>'')) AND (master_code='' OR EXISTS (SELECT 1 FROM askxuan_booking.consultation_order c WHERE c.user_id=booking.user_id AND c.master_code=booking.master_code AND c.payment_status='success' AND c.status='active' AND c.consult_fee>0 AND c.valid_from<=NOW() AND c.expires_at>NOW()))) payable FROM askxuan_booking.booking WHERE booking_no=?`
	case "consultation":
		return `SELECT user_id,CAST(ROUND(consult_fee*100) AS SIGNED) cents,(status='pending_payment' AND payment_status='pending') payable FROM askxuan_booking.consultation_order WHERE order_no=?`
	case "ai_report":
		return `SELECT user_id,price_cents cents,(status='ready' AND points_paid=0) payable FROM askxuan_ai.ai_report WHERE report_no=?`
	}
	return ""
}
func readOrder(ctx context.Context, q querySession, user string, r OrderRequest, lock bool) (order, error) {
	var o order
	query := orderSQL(r.OrderType)
	if query == "" || r.OrderNo == "" || len(r.OrderNo) > 64 {
		return o, common.ErrParam
	}
	if lock {
		query += " FOR UPDATE"
	}
	e := q.QueryRowCtx(ctx, &o, query, r.OrderNo)
	if errors.Is(e, sqlx.ErrNotFound) {
		return o, common.ErrForbidden
	}
	if e != nil {
		return o, e
	}
	if o.User != user {
		return o, common.ErrForbidden
	}
	if o.Cents <= 0 || o.Cents > balance.MaxCents {
		return o, balance.ErrConflict
	}
	if o.Payable == 1 {
		allowed, err := providerAllowsExistingPayment(ctx, q, r, lock)
		if err != nil {
			return o, err
		}
		if !allowed {
			o.Payable = 0
		}
	}
	return o, nil
}

// Preserve historical entitlements. New simulations must come from this cashier.
func aiReportPaid(ctx context.Context, q querySession, p *model.Payment, gross int64) (bool, error) {
	var n int64
	err := q.QueryRowCtx(ctx, &n, `SELECT COUNT(*) FROM payment p WHERE p.id=? AND p.status='success' AND p.amount>0
 AND (p.channel IN ('balance','wechat','alipay','stripe') OR (p.channel='mock' AND p.trade_no=CONCAT('SIM-',p.payment_no)) OR (p.channel='demo_balance' AND EXISTS (
 SELECT 1 FROM demo_wallet_ledger d WHERE d.user_id=p.user_id AND d.event_key=CONCAT('pay:',p.payment_no)
 AND d.reference_no=p.payment_no AND d.kind='payment' AND d.available_delta=-CAST(ROUND(p.amount*100) AS SIGNED))))
 AND NOT EXISTS (SELECT 1 FROM refund r WHERE r.payment_id=p.id AND r.status IN ('pending','processing','success'))
 AND (CAST(ROUND(p.amount*100) AS SIGNED)=? OR EXISTS (SELECT 1 FROM growth_transaction g
 WHERE g.payment_id=p.id AND g.user_id=p.user_id AND g.order_type=p.order_type AND g.order_no=p.order_no
 AND g.gross_cents=? AND g.paid_cents=CAST(ROUND(p.amount*100) AS SIGNED) AND g.refund_cents=0))`, p.Id, gross, gross)
	return n == 1, err
}
func (s *Store) Quote(ctx context.Context, user string, r OrderRequest) (Quote, error) {
	o, e := readOrder(ctx, s.DB, user, r, false)
	if e != nil {
		return Quote{}, e
	}
	if r.OrderType == "garden_order" && s.Mock {
		if err := s.checkGardenMock(ctx, s.DB, r.OrderNo); err != nil {
			return Quote{}, err
		}
	}
	if r.OrderType == "ai_report" {
		p, err := model.NewPaymentModel(s.DB).FindByIdempotencyKey(ctx, r.OrderType+":"+r.OrderNo)
		if err == nil {
			valid, err := aiReportPaid(ctx, s.DB, p, o.Cents)
			if err != nil {
				return Quote{}, err
			}
			if p.UserId != user || !valid {
				return Quote{}, balance.ErrConflict
			}
			return Quote{Cents: int64(p.Amount*100 + 0.5), Payment: p}, nil
		}
		if !errors.Is(err, sqlx.ErrNotFound) {
			return Quote{}, err
		}
	}
	if o.Payable != 1 {
		p, e := model.NewPaymentModel(s.DB).FindByIdempotencyKey(ctx, r.OrderType+":"+r.OrderNo)
		if e == nil && p.UserId == user && p.Status == "success" {
			return Quote{Cents: int64(p.Amount*100 + 0.5), Payment: p}, nil
		}
		return Quote{}, balance.ErrConflict
	}
	quote := Quote{Cents: o.Cents, MockEnabled: s.Mock, Experience: common.IsExperienceOrder(r.OrderNo)}
	if s.Mock && simulatedPurchase(r.OrderType, r.OrderNo) {
		quote.PointsEveryCents = points.CentsPerPoint
	}
	if s.Stripe != nil && !quote.Experience && !s.Mock {
		quote.StripeEnabled, e = s.Stripe.eligible(ctx, s.DB, r)
		if e != nil {
			return Quote{}, e
		}
		if r.OrderType == "diy_order" && s.Stripe.Live && quote.StripeEnabled {
			quote.PointsEveryCents = points.CentsPerPoint
		}
		if r.OrderType == "shop_order" || r.OrderType == "diy_order" || r.OrderType == "garden_order" {
			p, err := model.NewPaymentModel(s.DB).FindByIdempotencyKey(ctx, r.OrderType+":"+r.OrderNo)
			if err == nil {
				if p.UserId != user || p.Status != "pending" || p.Channel != "stripe" {
					return Quote{}, balance.ErrConflict
				}
				quote.Pending = p.PaymentNo
				quote.Cents = int64(p.Amount*100 + 0.5)
			} else if !errors.Is(err, sqlx.ErrNotFound) {
				return Quote{}, err
			}
		}
	}
	return quote, nil
}
func (s *Store) Checkout(ctx context.Context, user string, r OrderRequest) (CheckoutResult, error) {
	if r.Channel == "stripe" {
		return s.startStripe(ctx, user, r)
	}
	p, err := s.Pay(ctx, user, r)
	if err != nil {
		return CheckoutResult{}, err
	}
	out := CheckoutResult{Id: p.Id, PaymentNo: p.PaymentNo, Channel: p.Channel, Status: p.Status}
	if p.Channel == "mock" && simulatedPurchase(p.OrderType, p.OrderNo) {
		var earned int64
		if err := s.DB.QueryRowCtx(ctx, &earned, "SELECT COALESCE(SUM(points),0) FROM demo_purchase_reward WHERE payment_id=? AND buyer_id=?", p.Id, user); err != nil {
			return CheckoutResult{}, err
		}
		out.SimulatedPoints = &earned
	}
	return out, nil
}

// Pay is the synchronous simulation path. Only a verified Stripe result settles a card order.
func (s *Store) Pay(ctx context.Context, user string, r OrderRequest) (*model.Payment, error) {
	if !s.Mock || r.Channel != "mock" || r.QuoteID != "" {
		return nil, balance.ErrUnavailable
	}
	var p model.Payment
	e := s.DB.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		// Match the lock order used by card settlement.
		o, e := readOrder(ctx, tx, user, r, true)
		if e != nil {
			return e
		}
		if r.OrderType == "garden_order" {
			if err := s.checkGardenMock(ctx, tx, r.OrderNo); err != nil {
				return err
			}
		}
		e = tx.QueryRowCtx(ctx, &p, `SELECT id,payment_no,COALESCE(idempotency_key,'') idempotency_key,user_id,order_type,order_no,amount,channel,status,trade_no,create_time FROM payment WHERE idempotency_key=?`, r.OrderType+":"+r.OrderNo)
		if e == nil {
			if p.UserId != user || int64(p.Amount*100+0.5) != r.ExpectedCents || p.Channel != r.Channel || p.Status != "success" {
				return balance.ErrConflict
			}
			if r.OrderType == "ai_report" {
				valid, err := aiReportPaid(ctx, tx, &p, o.Cents)
				if err != nil {
					return err
				}
				if !valid {
					return balance.ErrConflict
				}
			}
			return nil
		}
		if !errors.Is(e, sqlx.ErrNotFound) {
			return e
		}
		if o.Payable != 1 || o.Cents != r.ExpectedCents {
			return balance.ErrConflict
		}
		no := "P" + strings.ReplaceAll(uuid.NewString(), "-", "")[:30]
		trade := "SIM-" + no
		res, e := tx.ExecCtx(ctx, `INSERT INTO payment(payment_no,idempotency_key,user_id,order_type,order_no,amount,channel,status,trade_no,create_time) VALUES(?,?,?,?,?,?/100,?,'success',?,NOW())`, no, r.OrderType+":"+r.OrderNo, user, r.OrderType, r.OrderNo, o.Cents, r.Channel, trade)
		if e != nil {
			return e
		}
		id, e := res.LastInsertId()
		if e != nil {
			return e
		}
		p = model.Payment{Id: id, PaymentNo: no, UserId: user, OrderType: r.OrderType, OrderNo: r.OrderNo, Amount: float64(o.Cents) / 100, Channel: r.Channel, Status: "success", TradeNo: trade}
		if err := recordSimulation(ctx, tx, &p, o.Cents); err != nil {
			return err
		}
		return settleOrder(ctx, tx, &p)
	})
	return &p, e
}

func settleOrder(ctx context.Context, tx sqlx.Session, p *model.Payment) error {
	var e error
	no, user := p.PaymentNo, p.UserId
	switch p.OrderType {
	case "garden_order":
		var changed sql.Result
		changed, e = tx.ExecCtx(ctx, `UPDATE garden_order SET status='paid',paid_at=NOW(),valid_until=CASE WHEN days=0 THEN NULL WHEN days IN (365,3650) THEN DATE_ADD(NOW(), INTERVAL (days DIV 365) YEAR) ELSE DATE_ADD(NOW(),INTERVAL days DAY) END WHERE order_no=? AND user_id=? AND status='pending'`, p.OrderNo, user)
		if e == nil {
			if n, err := changed.RowsAffected(); err != nil || n != 1 {
				return balance.ErrConflict
			}
		}
	case "shop_order":
		_, e = tx.ExecCtx(ctx, `UPDATE askxuan_order.shop_order SET status='paid' WHERE order_no=?`, p.OrderNo)
	case "diy_order":
		_, e = tx.ExecCtx(ctx, `UPDATE askxuan_diy.diy_order SET payment_status='success' WHERE order_no=?`, p.OrderNo)
	case "booking":
		_, e = tx.ExecCtx(ctx, `UPDATE askxuan_booking.booking SET status='pending',payment_no=?,payment_channel=?,payment_status='success' WHERE booking_no=?`, no, p.Channel, p.OrderNo)
		if e == nil {
			_, e = tx.ExecCtx(ctx, `INSERT INTO askxuan_booking.booking_status_log(booking_id,from_status,to_status,operator_id,operator_type,remark,create_time) VALUES(?,'pending_payment','pending',?,'user','支付成功，等待确认',NOW())`, p.OrderNo, user)
		}
	case "consultation":
		_, e = tx.ExecCtx(ctx, `UPDATE askxuan_booking.consultation_order SET status='active',payment_no=?,payment_channel=?,payment_status='success',valid_from=NOW(),expires_at=DATE_ADD(NOW(),INTERVAL valid_hours HOUR) WHERE order_no=?`, no, p.Channel, p.OrderNo)
	}
	if e != nil {
		return e
	}
	body, _ := json.Marshal(map[string]any{"paymentNo": no, "userId": user, "orderType": p.OrderType, "orderNo": p.OrderNo, "amount": p.Amount, "channel": p.Channel, "action": "success"})
	if e = mqoutbox.Enqueue(ctx, tx, "payment:"+no+":success", "payment", no, "payment.success", "payment.events", "", string(body)); e != nil {
		return e
	}
	return nil
}

// GrowthQuote creates a five-minute preview without reserving money. The order
// and its owner are checked using exactly the same rules as normal cash checkout.
func (s *Store) GrowthQuote(ctx context.Context, user string, r OrderRequest) (Quote, error) {
	quote, err := s.Quote(ctx, user, r)
	if err != nil {
		return quote, err
	}
	if r.OrderType == "garden_order" || quote.Payment != nil || s.Growth == nil || !quote.StripeEnabled || quote.Pending != "" {
		return quote, nil
	}
	err = s.DB.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		o, e := readOrder(ctx, tx, user, r, true)
		if e != nil {
			return e
		}
		if o.Payable != 1 {
			return balance.ErrConflict
		}
		if e := s.noCardPending(ctx, tx, r); e != nil {
			return e
		}
		p, e := s.Growth.PreviewTx(ctx, tx, user, r.OrderType, r.OrderNo, o.Cents)
		if e != nil {
			return e
		}
		quote.Pricing = &p
		quote.Cents = p.Payable
		return nil
	})
	if errors.Is(err, growth.ErrUnavailable) {
		return quote, nil // Feature shutdown must not block ordinary cash checkout.
	}
	return quote, err
}
func (s *Store) Reserve(ctx context.Context, user string, r OrderRequest) (*growth.PriceQuote, error) {
	if r.OrderType == "garden_order" || s.Growth == nil || s.Stripe == nil || s.Mock || common.IsExperienceOrder(r.OrderNo) {
		return nil, balance.ErrUnavailable
	}
	var quote growth.PriceQuote
	err := s.DB.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		o, e := readOrder(ctx, tx, user, r, true)
		if e != nil {
			return e
		}
		if o.Payable != 1 {
			return balance.ErrConflict
		}
		if e := s.noCardPending(ctx, tx, r); e != nil {
			return e
		}
		ok, e := s.Stripe.eligible(ctx, tx, r)
		if e != nil {
			return e
		}
		if !ok {
			return balance.ErrUnavailable
		}
		quote, e = s.Growth.ReserveTx(ctx, tx, user, r.OrderType, r.OrderNo, r.QuoteID, r.OfferKind, r.CouponID, r.ExpectedCents, o.Cents)
		return e
	})
	return &quote, err
}
