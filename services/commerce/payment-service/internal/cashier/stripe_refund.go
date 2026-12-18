package cashier

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/askxuan/common"
	"github.com/askxuan/common/mqoutbox"
	"github.com/askxuan/payment-service/internal/balance"
	"github.com/askxuan/payment-service/internal/model"
	"github.com/askxuan/payment-service/internal/points"
	"github.com/google/uuid"
	"github.com/stripe/stripe-go/v84"
	"github.com/stripe/stripe-go/v84/webhook"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func (s *Store) QueueRefund(ctx context.Context, no string, amount float64, reason string) (model.Refund, error) {
	var refund model.Refund
	cents, err := balance.Cents(amount)
	if err != nil || len([]rune(reason)) > 255 {
		return refund, common.ErrParam
	}
	if s.Stripe == nil {
		return refund, balance.ErrUnavailable
	}
	err = s.DB.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		var p cardPayment
		if err := tx.QueryRowCtx(ctx, &p, cardSelect+" FOR UPDATE", no); err != nil {
			return err
		}
		if p.Live != s.Stripe.Live || p.Cents != cents || p.Intent == "" {
			return balance.ErrConflict
		}
		if p.Status == "refunding" || p.Status == "refunded" {
			return tx.QueryRowCtx(ctx, &refund, `SELECT id,refund_no,payment_id,amount,reason,status,create_time FROM refund WHERE payment_id=? ORDER BY id DESC LIMIT 1`, p.ID)
		}
		if p.Status != "success" {
			return balance.ErrConflict
		}
		refund = model.Refund{RefundNo: "RF" + strings.ReplaceAll(uuid.NewString(), "-", "")[:30], PaymentId: p.ID, Amount: amount, Reason: reason, Status: "processing"}
		res, err := tx.ExecCtx(ctx, "INSERT INTO refund(refund_no,payment_id,amount,reason,status,create_time) VALUES(?,?,?/100,?,'processing',NOW())", refund.RefundNo, p.ID, cents, reason)
		if err != nil {
			return err
		}
		if refund.Id, err = res.LastInsertId(); err != nil {
			return err
		}
		if _, err = tx.ExecCtx(ctx, "UPDATE payment SET status='refunding' WHERE id=?", p.ID); err != nil {
			return err
		}
		_, err = tx.ExecCtx(ctx, "UPDATE stripe_checkout SET refund_id=NULL,next_check_at=NOW() WHERE payment_id=?", p.ID)
		return err
	})
	return refund, err
}

// Record the original-method refund only once Stripe has confirmed its final status.
func (s *Store) syncRefund(ctx context.Context, p cardPayment) error {
	var r struct {
		ID int64  `db:"id"`
		No string `db:"refund_no"`
	}
	if err := s.DB.QueryRowCtx(ctx, &r, "SELECT id,refund_no FROM refund WHERE payment_id=? AND status='processing' ORDER BY id DESC LIMIT 1", p.ID); err != nil {
		return err
	}
	var result *stripe.Refund
	var err error
	if p.Refund == "" {
		params := &stripe.RefundCreateParams{PaymentIntent: stripe.String(p.Intent), Amount: stripe.Int64(p.Cents), Metadata: map[string]string{"refund_no": r.No}}
		params.SetIdempotencyKey("refund:" + r.No)
		result, err = s.Stripe.Client.V1Refunds.Create(ctx, params)
	} else {
		result, err = s.Stripe.Client.V1Refunds.Retrieve(ctx, p.Refund, nil)
	}
	if err != nil {
		return err
	}
	if result.ID == "" || result.PaymentIntent == nil || result.PaymentIntent.ID != p.Intent || result.Amount != p.Cents || result.Currency != "cny" || (p.Refund != "" && p.Refund != result.ID) {
		return balance.ErrConflict
	}
	return s.DB.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		var current cardPayment
		if err := tx.QueryRowCtx(ctx, &current, cardSelect+" FOR UPDATE", p.No); err != nil {
			return err
		}
		if current.Status != "refunding" {
			return nil
		}
		if current.Refund != "" && current.Refund != result.ID {
			return balance.ErrConflict
		}
		if _, err := tx.ExecCtx(ctx, `UPDATE stripe_checkout SET refund_id=?,next_check_at=NOW()+INTERVAL 60 SECOND WHERE payment_id=?`, result.ID, p.ID); err != nil {
			return err
		}
		status := "success"
		switch result.Status {
		case "succeeded":
		case "failed", "canceled":
			status = "failed"
		default:
			return nil
		}
		update, err := tx.ExecCtx(ctx, "UPDATE refund SET status=? WHERE id=? AND status='processing'", status, r.ID)
		if err != nil {
			return err
		}
		if n, _ := update.RowsAffected(); n != 1 {
			return balance.ErrConflict
		}
		if status == "failed" {
			_, err = tx.ExecCtx(ctx, "UPDATE payment SET status='success' WHERE id=?", p.ID)
			return err
		}
		if p.Kind == "garden_order" {
			if err := model.RevokeGarden(ctx, tx, p.Order, p.User); err != nil {
				return err
			}
		} else {
			if s.Growth != nil {
				if err := s.Growth.ReverseTx(ctx, tx, p.ID); err != nil {
					return err
				}
			}
			if err := points.Reverse(ctx, tx, p.ID, r.ID); err != nil {
				return err
			}
		}
		if _, err = tx.ExecCtx(ctx, "UPDATE payment SET status='refunded' WHERE id=?", p.ID); err != nil {
			return err
		}
		body, _ := json.Marshal(map[string]any{"paymentNo": p.No, "refundNo": r.No, "userId": p.User, "orderType": p.Kind, "orderNo": p.Order, "amount": float64(p.Cents) / 100, "action": "refunded", "status": "success", "channel": "stripe"})
		if err := mqoutbox.Enqueue(ctx, tx, "payment:"+p.No+":refunded", "payment", p.No, "payment.refunded", "payment.events", "", string(body)); err != nil {
			return err
		}
		return mqoutbox.Enqueue(ctx, tx, "refund:"+r.No+":success", "refund", r.No, "refund.completed", "payment.events", "", string(body))
	})
}

var ErrStripeSignature = errors.New("invalid Stripe webhook")

// Signatures authenticate the notification. Fetch current provider state so retries and reordered events converge.
func (s *Store) StripeEvent(ctx context.Context, raw []byte, header string) error {
	if s.Stripe == nil || webhook.ValidatePayload(raw, header, s.Stripe.secret) != nil {
		return ErrStripeSignature
	}
	var event struct {
		Type string `json:"type"`
		Live *bool  `json:"livemode"`
		Data struct {
			Object struct {
				ID     string `json:"id"`
				Ref    string `json:"client_reference_id"`
				Intent string `json:"payment_intent"`
			} `json:"object"`
		} `json:"data"`
	}
	if json.Unmarshal(raw, &event) != nil || event.Live == nil || *event.Live != s.Stripe.Live {
		return ErrStripeSignature
	}
	obj := event.Data.Object
	var p cardPayment
	switch event.Type {
	case "checkout.session.completed", "checkout.session.expired", "checkout.session.async_payment_succeeded", "checkout.session.async_payment_failed":
		err := s.DB.QueryRowCtx(ctx, &p, cardSelect, obj.Ref)
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if p.Status != "pending" {
			return nil
		}
		if obj.ID == "" || p.Session != obj.ID || p.Live != *event.Live {
			return balance.ErrConflict
		}
		return s.Recheck(ctx, p.No)
	case "refund.created", "refund.updated", "refund.failed", "charge.refunded", "charge.dispute.created", "charge.dispute.updated", "charge.dispute.closed":
		if obj.Intent == "" || obj.ID == "" {
			return ErrStripeSignature
		}
		var no string
		err := s.DB.QueryRowCtx(ctx, &no, "SELECT payment_no FROM payment WHERE channel='stripe' AND trade_no=?", obj.Intent)
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if strings.HasPrefix(event.Type, "charge.dispute.") {
			d, err := s.Stripe.Client.V1Disputes.Retrieve(ctx, obj.ID, nil)
			if err != nil {
				return err
			}
			if d.PaymentIntent == nil || d.PaymentIntent.ID != obj.Intent || d.Livemode != *event.Live {
				return balance.ErrConflict
			}
			_, err = s.DB.ExecCtx(ctx, "UPDATE stripe_checkout c JOIN payment p ON p.id=c.payment_id SET c.dispute_status=?,c.checked_at=NOW() WHERE p.payment_no=? AND c.live_mode=?", string(d.Status), no, *event.Live)
			return err
		}
		return s.Recheck(ctx, no)
	}
	return nil
}

func (s *Store) verifyCharge(ctx context.Context, p cardPayment) error {
	params := &stripe.PaymentIntentRetrieveParams{}
	params.AddExpand("latest_charge")
	pi, err := s.Stripe.Client.V1PaymentIntents.Retrieve(ctx, p.Intent, params)
	if err != nil {
		return err
	}
	if pi.ID != p.Intent || pi.Livemode != p.Live || pi.Currency != "cny" || pi.AmountReceived != p.Cents || pi.Status != "succeeded" || pi.LatestCharge == nil {
		return balance.ErrConflict
	}
	refunded := int64(0)
	if p.Status == "refunded" {
		refunded = p.Cents
	}
	if pi.LatestCharge.AmountRefunded != refunded {
		// An external/partial refund needs review, not another API refund.
		_, err = s.DB.ExecCtx(ctx, "UPDATE stripe_checkout SET dispute_status='refund_mismatch' WHERE payment_id=?", p.ID)
	}
	return err
}
