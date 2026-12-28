package cashier

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/askxuan/common"
	"github.com/askxuan/payment-service/internal/balance"
	"github.com/askxuan/payment-service/internal/config"
	"github.com/askxuan/payment-service/internal/model"
	"github.com/askxuan/payment-service/internal/points"
	"github.com/google/uuid"
	"github.com/stripe/stripe-go/v84"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type Stripe struct {
	Client *stripe.Client
	config.StripeConfig
	secret string
}

func NewStripe(c config.StripeConfig) (*Stripe, error) {
	if !c.Enabled {
		return nil, nil
	}
	u, err := url.Parse(c.ReturnOrigin)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return nil, errors.New("configure Stripe ReturnOrigin as an HTTPS origin")
	}
	c.ReturnOrigin = "https://" + u.Host
	keyFile, e := os.ReadFile(c.APIKeyFile)
	secretFile, e2 := os.ReadFile(c.WebhookSecretFile)
	key, secret := strings.TrimSpace(string(keyFile)), strings.TrimSpace(string(secretFile))
	mode := "test"
	if c.Live {
		mode = "live"
	}
	if e != nil || e2 != nil || (!strings.HasPrefix(key, "sk_"+mode+"_") && !strings.HasPrefix(key, "rk_"+mode+"_")) || !strings.HasPrefix(secret, "whsec_") {
		return nil, errors.New("invalid Stripe credential files or mode")
	}
	backends := stripe.NewBackendsWithConfig(&stripe.BackendConfig{HTTPClient: &http.Client{Timeout: 10 * time.Second}, MaxNetworkRetries: stripe.Int64(0), LeveledLogger: &stripe.LeveledLogger{Level: stripe.LevelNull}})
	return &Stripe{Client: stripe.NewClient(key, stripe.WithBackends(backends)), StripeConfig: c, secret: secret}, nil
}

// Only positive, explicitly approved item IDs qualify. Never infer approval from an order title.
func (c *Stripe) eligible(ctx context.Context, q sqlx.Session, r OrderRequest) (bool, error) {
	var ids []int64
	var query string
	switch r.OrderType {
	case "garden_order":
		return c.gardenEligible(ctx, q, r.OrderNo)
	case "shop_order":
		ids = c.ProductIDs
		query = `SELECT i.product_id FROM askxuan_order.shop_order o JOIN askxuan_order.shop_order_item i ON o.id=i.order_id WHERE o.order_no=? AND o.address_id>0`
	case "diy_order":
		ids = c.MaterialIDs
		query = `SELECT i.material_id FROM askxuan_diy.diy_order o JOIN askxuan_diy.diy_order_item i ON o.id=i.order_id
    WHERE o.order_no=? AND o.address_id>0 AND o.bless_fee=0 AND o.material_fee=o.total_fee
    AND ((o.source='custom' AND o.creator_id='' AND o.creator_share_rate=0)
      OR (o.source IN ('custom','design_square') AND o.creator_id<>'' AND o.creator_id<>o.user_id
        AND JSON_TYPE(JSON_EXTRACT(IF(JSON_VALID(o.design_snapshot),o.design_snapshot,'{}'),'$.rewardPublicationId'))='INTEGER' AND JSON_EXTRACT(IF(JSON_VALID(o.design_snapshot),o.design_snapshot,'{}'),'$.rewardPublicationId') > 0
        AND JSON_TYPE(JSON_EXTRACT(IF(JSON_VALID(o.design_snapshot),o.design_snapshot,'{}'),'$.rewardDesignId'))='INTEGER' AND JSON_EXTRACT(IF(JSON_VALID(o.design_snapshot),o.design_snapshot,'{}'),'$.rewardDesignId') > 0))
    AND JSON_TYPE(IF(JSON_VALID(o.pricing_snapshot),o.pricing_snapshot,'null'))='OBJECT'
    AND JSON_EXTRACT(IF(JSON_VALID(o.pricing_snapshot),o.pricing_snapshot,'null'),'$.consecration') IS NULL`
	default:
		return false, nil
	}
	if len(ids) == 0 {
		return false, nil
	}
	var items []int64
	if err := q.QueryRowsCtx(ctx, &items, query, r.OrderNo); err != nil {
		return false, err
	}
	return approvedMaterials(items, ids), nil
}

type cardPayment struct {
	ID      int64  `db:"id"`
	No      string `db:"payment_no"`
	User    string `db:"user_id"`
	Kind    string `db:"order_type"`
	Order   string `db:"order_no"`
	Cents   int64  `db:"cents"`
	Status  string `db:"status"`
	Intent  string `db:"trade_no"`
	Session string `db:"session_id"`
	Live    bool   `db:"live_mode"`
	Gross   int64  `db:"gross_cents"`
	Quote   string `db:"quote_id"`
	Due     bool   `db:"due"`
	Refund  string `db:"refund_id"`
}

const cardSelect = `SELECT p.id,p.payment_no,p.user_id,p.order_type,p.order_no,CAST(ROUND(p.amount*100) AS SIGNED) cents,p.status,p.trade_no,
 COALESCE(c.session_id,'') session_id,c.live_mode,c.gross_cents,c.quote_id,(c.deadline<=NOW()) due,COALESCE(c.refund_id,'') refund_id
 FROM payment p JOIN stripe_checkout c ON c.payment_id=p.id WHERE p.channel='stripe' AND p.payment_no=?`

func (s *Store) noCardPending(ctx context.Context, tx sqlx.Session, r OrderRequest) error {
	var n int64
	if err := tx.QueryRowCtx(ctx, &n, "SELECT COUNT(*) FROM payment WHERE idempotency_key=?", r.OrderType+":"+r.OrderNo); err != nil {
		return err
	}
	if n != 0 {
		return balance.ErrConflict
	}
	return nil
}

func (s *Store) startStripe(ctx context.Context, user string, r OrderRequest) (CheckoutResult, error) {
	var result CheckoutResult
	garden := r.OrderType == "garden_order" && s.gardenMode() != "" && r.QuoteID == ""
	if s.Stripe == nil || s.Mock || common.IsExperienceOrder(r.OrderNo) || (r.OrderType != "shop_order" && r.OrderType != "diy_order" && !garden) {
		return result, balance.ErrUnavailable
	}
	var no string
	err := s.DB.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		o, err := readOrder(ctx, tx, user, r, true)
		if err != nil {
			return err
		}
		if o.Payable != 1 || r.ExpectedCents < 1 || r.ExpectedCents > 99999999 {
			return balance.ErrConflict
		}
		ok, err := s.Stripe.eligible(ctx, tx, r)
		if err != nil {
			return err
		}
		if !ok {
			return balance.ErrUnavailable
		}
		key := r.OrderType + ":" + r.OrderNo
		var existing struct {
			No      string `db:"payment_no"`
			Cents   int64  `db:"cents"`
			User    string `db:"user_id"`
			Channel string `db:"channel"`
			Status  string `db:"status"`
		}
		err = tx.QueryRowCtx(ctx, &existing, `SELECT payment_no,CAST(ROUND(amount*100) AS SIGNED) cents,user_id,channel,status FROM payment WHERE idempotency_key=? FOR UPDATE`, key)
		if err == nil {
			if existing.User != user || existing.Cents != r.ExpectedCents || existing.Channel != "stripe" || existing.Status != "pending" {
				return balance.ErrConflict
			}
			no = existing.No
			return nil
		}
		if !errors.Is(err, sqlx.ErrNotFound) {
			return err
		}
		no = "P" + strings.ReplaceAll(uuid.NewString(), "-", "")[:30]
		if r.QuoteID != "" {
			if s.Growth == nil {
				return balance.ErrConflict
			}
			if _, err = s.Growth.PayableTx(ctx, tx, user, r.OrderType, r.OrderNo, r.QuoteID, o.Cents, r.ExpectedCents); err != nil {
				return err
			}
			// A checkout holds its quoted benefits until Stripe confirms payment or expiration.
			if _, err = tx.ExecCtx(ctx, `UPDATE growth_quote SET status='stripe_pending',payment_no=? WHERE quote_id=?`, no, r.QuoteID); err != nil {
				return err
			}
		} else if o.Cents != r.ExpectedCents {
			return balance.ErrConflict
		}
		insert, err := tx.ExecCtx(ctx, `INSERT INTO payment(payment_no,idempotency_key,user_id,order_type,order_no,amount,channel,status,trade_no,create_time) VALUES(?,?,?,?,?,?/100,'stripe','pending','',NOW())`, no, key, user, r.OrderType, r.OrderNo, r.ExpectedCents)
		if err != nil {
			return err
		}
		id, err := insert.LastInsertId()
		if err != nil {
			return err
		}
		_, err = tx.ExecCtx(ctx, `INSERT INTO stripe_checkout(payment_id,live_mode,gross_cents,quote_id,deadline,next_check_at)
        VALUES(?,?,?,?,LEAST(NOW()+INTERVAL 15 MINUTE,COALESCE((SELECT payment_expire_time FROM askxuan_order.shop_order WHERE order_no=? AND ?='shop_order'),NOW()+INTERVAL 15 MINUTE)),NOW()+INTERVAL 15 SECOND)`, id, s.Stripe.Live, o.Cents, r.QuoteID, r.OrderNo, r.OrderType)
		return err
	})
	if err != nil {
		return result, err
	}
	return s.CheckoutStatus(ctx, user, no, false)
}

// Recover a lost create response by using the same merchant payment number, never the browser's price.
func (c *Stripe) create(ctx context.Context, p cardPayment) (*stripe.CheckoutSession, error) {
	path := c.ReturnOrigin + "/c/payments/return?payment=" + url.QueryEscape(p.No)
	label := "问玄商城订单"
	if p.Kind == "diy_order" {
		label = "问玄定制手串"
	} else if p.Kind == "garden_order" {
		label = gardenBrand + " · 数字内容与平台支持"
	}
	params := &stripe.CheckoutSessionCreateParams{
		Mode: stripe.String("payment"), ClientReferenceID: stripe.String(p.No), PaymentMethodTypes: []*string{stripe.String("card")},
		SuccessURL: stripe.String(path), CancelURL: stripe.String(path + "&cancel=1"),
		AdaptivePricing:   &stripe.CheckoutSessionCreateAdaptivePricingParams{Enabled: stripe.Bool(p.Kind == "garden_order" && c.GardenAdaptivePricing)},
		PaymentIntentData: &stripe.CheckoutSessionCreatePaymentIntentDataParams{Metadata: map[string]string{"payment_no": p.No}},
		LineItems: []*stripe.CheckoutSessionCreateLineItemParams{{Quantity: stripe.Int64(1), PriceData: &stripe.CheckoutSessionCreateLineItemPriceDataParams{
			Currency: stripe.String("cny"), UnitAmount: stripe.Int64(p.Cents), ProductData: &stripe.CheckoutSessionCreateLineItemPriceDataProductDataParams{Name: stripe.String(label)},
		}}},
	}
	params.SetIdempotencyKey("checkout:" + p.No)
	return c.Client.V1CheckoutSessions.Create(ctx, params)
}

func (s *Store) CheckoutStatus(ctx context.Context, user, no string, cancel bool) (CheckoutResult, error) {
	var p cardPayment
	if s.Stripe == nil || user == "" || no == "" {
		return CheckoutResult{}, balance.ErrUnavailable
	}
	if err := s.DB.QueryRowCtx(ctx, &p, cardSelect, no); err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return CheckoutResult{}, common.ErrPaymentNotFound
		}
		return CheckoutResult{}, err
	}
	if p.User != user {
		return CheckoutResult{}, common.ErrForbidden
	}
	result, err := s.syncCard(ctx, p, cancel)
	if err == nil && p.Kind == "garden_order" {
		result.GardenOrderNo = p.Order
	}
	if err == nil && p.Kind == "diy_order" && p.Live && result.Status == "success" {
		// The return page shows the actual award, even if the rule changes later.
		var earned int64
		err = s.DB.QueryRowCtx(ctx, &earned, "SELECT COALESCE(SUM(awarded-reversed),0) FROM points_payment_award WHERE payment_id=? AND user_id=?", p.ID, user)
		if err == nil {
			result.DIY = &DIYReceipt{AmountCents: p.Cents, Points: earned}
		}
	}
	return result, err
}

func (s *Store) syncCard(ctx context.Context, p cardPayment, cancel bool) (CheckoutResult, error) {
	result := CheckoutResult{Id: p.ID, PaymentNo: p.No, Status: p.Status, Channel: "stripe"}
	c := s.Stripe
	if c == nil || p.Live != c.Live {
		return result, balance.ErrUnavailable
	}
	if p.Status != "pending" {
		return result, nil
	}
	var session *stripe.CheckoutSession
	var err error
	if p.Session == "" {
		// No URL is returned to the customer until its session ID is committed.
		if cancel || p.Due {
			return s.applyCard(ctx, p, nil)
		}
		session, err = c.create(ctx, p)
	} else {
		session, err = c.Client.V1CheckoutSessions.Retrieve(ctx, p.Session, nil)
	}
	if err != nil {
		return result, err
	}
	if session.ID == "" || session.ClientReferenceID != p.No || session.Livemode != p.Live || session.AmountTotal != p.Cents || session.Currency != "cny" || session.Mode != "payment" || (p.Session != "" && p.Session != session.ID) {
		return result, balance.ErrConflict
	}
	if p.Session == "" {
		_, err = s.DB.ExecCtx(ctx, `UPDATE stripe_checkout SET session_id=? WHERE payment_id=? AND session_id IS NULL`, session.ID, p.ID)
		if err != nil {
			return result, err
		}
		if err = s.DB.QueryRowCtx(ctx, &p, cardSelect, p.No); err != nil {
			return result, err
		}
		if p.Session != session.ID || p.Status != "pending" {
			return result, balance.ErrConflict
		}
	}
	if session.Status == "open" && (cancel || p.Due) {
		expired, e := c.Client.V1CheckoutSessions.Expire(ctx, p.Session, nil)
		if e != nil {
			return result, e
		}
		if expired.ID != p.Session || expired.Status != "expired" || expired.PaymentStatus != "unpaid" {
			return result, balance.ErrConflict
		}
		return s.applyCard(ctx, p, nil)
	}
	if session.Status == "open" {
		u, err := url.Parse(session.URL)
		if err != nil || u.Scheme != "https" || u.Host != "checkout.stripe.com" || u.User != nil {
			return result, balance.ErrConflict
		}
		result.PayURL = session.URL
		return result, nil
	}
	if session.Status == "complete" && session.PaymentStatus == "paid" && session.PaymentIntent != nil && session.PaymentIntent.ID != "" {
		return s.applyCard(ctx, p, session)
	}
	if session.Status == "expired" && session.PaymentStatus == "unpaid" {
		return s.applyCard(ctx, p, nil)
	}
	return result, nil
}

func (s *Store) applyCard(ctx context.Context, p cardPayment, paid *stripe.CheckoutSession) (CheckoutResult, error) {
	result := CheckoutResult{Id: p.ID, PaymentNo: p.No, Channel: "stripe"}
	err := s.DB.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		// Pending payments reserve the order even if the notification follows the local deadline.
		var o order
		query := `SELECT user_id,CAST(ROUND(pay_amount*100) AS SIGNED) cents,(status='pending_payment') payable FROM askxuan_order.shop_order WHERE order_no=? FOR UPDATE`
		if p.Kind == "diy_order" || p.Kind == "garden_order" {
			query = orderSQL(p.Kind) + " FOR UPDATE"
		}
		if err := tx.QueryRowCtx(ctx, &o, query, p.Order); err != nil {
			return err
		}
		var row cardPayment
		if err := tx.QueryRowCtx(ctx, &row, cardSelect+" FOR UPDATE", p.No); err != nil {
			return err
		}
		if row.Status != "pending" {
			result.Status = row.Status
			return nil
		}
		if row.Session != p.Session || row.Live != p.Live {
			return balance.ErrConflict
		}
		if p.Quote != "" {
			if _, err := tx.ExecCtx(ctx, `UPDATE growth_quote SET status='held',expires_at=IF(?,expires_at,0) WHERE quote_id=? AND payment_no=? AND status='stripe_pending'`, paid != nil, p.Quote, p.No); err != nil {
				return err
			}
		}
		if paid == nil {
			result.Status = "closed"
			_, err := tx.ExecCtx(ctx, `UPDATE payment SET status='closed',idempotency_key=NULL WHERE id=?`, p.ID)
			return err
		}
		if o.User != p.User || o.Payable != 1 || o.Cents != p.Gross {
			return balance.ErrConflict
		}
		if _, err := tx.ExecCtx(ctx, `UPDATE payment SET status='success',trade_no=? WHERE id=?`, paid.PaymentIntent.ID, p.ID); err != nil {
			return err
		}
		if _, err := tx.ExecCtx(ctx, `INSERT INTO payment_log(payment_id,action,request,response,create_time) VALUES(?,'callback','stripe','success',NOW())`, p.ID); err != nil {
			return err
		}
		if s.Growth != nil && p.Kind != "garden_order" {
			if err := s.Growth.PaidTx(ctx, tx, p.User, p.Kind, p.Order, p.ID, p.No, p.Gross, p.Cents, p.Quote); err != nil {
				return err
			}
		} else if p.Quote != "" {
			return balance.ErrConflict
		}
		if p.Kind != "garden_order" && (p.Kind != "diy_order" || row.Live) {
			if err := points.Award(ctx, tx, p.ID); err != nil {
				return err
			}
		}
		result.Status = "success"
		return settleOrder(ctx, tx, &model.Payment{PaymentNo: p.No, UserId: p.User, OrderType: p.Kind, OrderNo: p.Order, Amount: float64(p.Cents) / 100, Channel: "stripe"})
	})
	return result, err
}

func (s *Store) Start(ctx context.Context) {
	if s.Stripe == nil {
		return
	}
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.Reconcile(ctx)
			}
		}
	}()
}
func (s *Store) Reconcile(ctx context.Context) {
	var list []string
	if err := s.DB.QueryRowsCtx(ctx, &list, `SELECT p.payment_no FROM stripe_checkout c JOIN payment p ON p.id=c.payment_id
 WHERE c.live_mode=? AND p.status IN ('pending','refunding') AND c.next_check_at<=NOW() ORDER BY c.next_check_at LIMIT 30`, s.Stripe.Live); err != nil {
		logx.Error("Stripe reconciliation query failed")
		return
	}
	for _, no := range list {
		if ctx.Err() != nil {
			return
		}
		if err := s.Recheck(ctx, no); err != nil {
			logx.Errorf("Stripe payment needs reconciliation: %s", no)
		}
	}
}
func (s *Store) Recheck(ctx context.Context, no string) error {
	if s.Stripe == nil {
		return balance.ErrUnavailable
	}
	var p cardPayment
	if err := s.DB.QueryRowCtx(ctx, &p, cardSelect, no); err != nil {
		return err
	}
	if p.Live != s.Stripe.Live {
		return balance.ErrConflict
	}
	if _, err := s.DB.ExecCtx(ctx, "UPDATE stripe_checkout SET next_check_at=IF(deadline>NOW(),LEAST(deadline,NOW()+INTERVAL 30 SECOND),NOW()+INTERVAL 30 SECOND) WHERE payment_id=?", p.ID); err != nil {
		return err
	}
	var err error
	switch p.Status {
	case "pending":
		_, err = s.syncCard(ctx, p, false)
	case "refunding":
		err = s.syncRefund(ctx, p)
	case "success", "refunded":
		err = s.verifyCharge(ctx, p)
	default:
		return fmt.Errorf("no pending card transaction")
	}
	if err == nil {
		_, err = s.DB.ExecCtx(ctx, "UPDATE stripe_checkout SET checked_at=NOW() WHERE payment_id=?", p.ID)
	}
	return err
}
