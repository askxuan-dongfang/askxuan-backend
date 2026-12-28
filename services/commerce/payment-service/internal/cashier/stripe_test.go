package cashier

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/askxuan/payment-service/internal/balance"
	"github.com/askxuan/payment-service/internal/config"
	"github.com/stripe/stripe-go/v84"
	"github.com/stripe/stripe-go/v84/webhook"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// Replace HTTP entirely. Tests never contact a Stripe account.
type simulatedStripe struct {
	t           *testing.T
	ref         string
	state       string
	total       int64
	refundState string
	garden      bool
	live        bool
	amount      int64
}

func (f *simulatedStripe) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := req.ParseForm(); err != nil {
		return nil, err
	}
	path := req.URL.Path
	var body string
	if f.amount == 0 {
		f.amount = 990
	}
	amount := fmt.Sprint(f.amount)
	switch {
	case strings.HasPrefix(path, "/v1/checkout/sessions"):
		if path == "/v1/checkout/sessions" {
			f.ref = req.Form.Get("client_reference_id")
			if f.garden && (req.Form.Get("adaptive_pricing[enabled]") != "true" || req.Form.Get("line_items[0][price_data][product_data][name]") != "问玄·十方 · 数字内容与平台支持") {
				f.t.Fatal("wrong garden checkout")
			}
			if f.ref == "" || req.Form.Get("payment_method_types[0]") != "card" || req.Form.Get("payment_method_types[1]") != "" || req.Form.Get("line_items[0][price_data][unit_amount]") != amount || req.Form.Get("line_items[0][price_data][currency]") != "cny" || req.Header.Get("Idempotency-Key") != "checkout:"+f.ref || !strings.HasPrefix(req.Form.Get("success_url"), "https://shop.example/c/payments/return?payment=") {
				f.t.Fatalf("unexpected checkout payload: %v", req.Form)
			}
			f.state = "open"
		}
		if strings.HasSuffix(path, "/expire") {
			f.state = "expired"
		}
		paid := "unpaid"
		if f.state == "complete" {
			paid = "paid"
		}
		body = fmt.Sprintf(`{"object":"checkout.session","id":"cs_%s","mode":"payment","currency":"cny","client_reference_id":"%s","amount_total":%d,"status":"%s","payment_status":"%s","livemode":%t,"payment_intent":"pi_%s","url":"https://checkout.stripe.com/c/pay/test"}`, f.ref, f.ref, f.total, f.state, paid, f.live, f.ref)
	case strings.HasPrefix(path, "/v1/refunds"):
		if req.Method == "POST" && (req.Form.Get("payment_intent") != "pi_"+f.ref || req.Form.Get("amount") != amount || !strings.HasPrefix(req.Header.Get("Idempotency-Key"), "refund:RF")) {
			f.t.Fatal("wrong refund request")
		}
		body = fmt.Sprintf(`{"object":"refund","id":"re_%s","status":"%s","payment_intent":"pi_%s","amount":%d,"currency":"cny"}`, f.ref, f.refundState, f.ref, f.amount)
	default:
		return nil, fmt.Errorf("unhandled Stripe test request %s", path)
	}
	return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
}
func fixtureStripe(t *testing.T) (*Stripe, *simulatedStripe) {
	f := &simulatedStripe{t: t, total: 990, refundState: "pending"}
	client := stripe.NewClient("fixture", stripe.WithBackends(stripe.NewBackends(&http.Client{Transport: f})))
	return &Stripe{Client: client, secret: "fixture", StripeConfig: config.StripeConfig{ReturnOrigin: "https://shop.example", ProductIDs: []int64{42}, MaterialIDs: []int64{7}}}, f
}
func TestCardBoundary(t *testing.T) {
	ctx := context.Background()
	c, f := fixtureStripe(t)
	if _, err := c.create(ctx, cardPayment{No: "test", Cents: 990, Kind: "shop_order"}); err != nil || f.ref != "test" {
		t.Fatal(err)
	}
	s := Store{Stripe: c}
	for _, kind := range []string{"booking", "consultation", "ai_report", "recharge", "wallet"} {
		if _, err := s.Checkout(ctx, "1", OrderRequest{OrderType: kind, Channel: "stripe"}); !errors.Is(err, balance.ErrUnavailable) {
			t.Fatal(kind, err)
		}
	}
	for _, ch := range []string{"mock", "demo_balance", "balance", "wechat", "alipay"} {
		if _, err := s.Checkout(ctx, "1", OrderRequest{OrderType: "shop_order", Channel: ch}); !errors.Is(err, balance.ErrUnavailable) {
			t.Fatal(ch, err)
		}
	}
	raw := []byte(`{"type":"checkout.session.completed","livemode":true}`)
	signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: raw, Secret: c.secret})
	if !errors.Is(s.StripeEvent(ctx, raw, signed.Header), ErrStripeSignature) || !errors.Is(s.StripeEvent(ctx, raw, "invalid"), ErrStripeSignature) {
		t.Fatal("accepted untrusted event or wrong mode")
	}
}
func testStripeMySQL(t *testing.T, db sqlx.SqlConn) {
	ctx := context.Background()
	c, f := fixtureStripe(t)
	s := Store{Stripe: c, DB: db}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.ExecCtx(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	sql, err := os.ReadFile("../../../../../scripts/db/20261216_stripe_checkout.sql")
	if err != nil {
		t.Fatal(err)
	}
	exec(strings.Split(string(sql), ";")[0])
	exec("CREATE TABLE payment_log(payment_id BIGINT,action VARCHAR(20),request TEXT,response TEXT,create_time DATETIME)")
	exec("ALTER TABLE askxuan_order.shop_order ADD id BIGINT AUTO_INCREMENT UNIQUE, ADD address_id BIGINT DEFAULT 1")
	exec("CREATE TABLE askxuan_order.shop_order_item(order_id BIGINT, product_id BIGINT)")
	exec("ALTER TABLE askxuan_diy.diy_order ADD id BIGINT AUTO_INCREMENT UNIQUE, ADD address_id BIGINT DEFAULT 1, ADD design_snapshot TEXT, ADD source VARCHAR(16) DEFAULT 'custom', ADD creator_id VARCHAR(32) DEFAULT '', ADD creator_share_rate INT DEFAULT 0, ADD material_fee DECIMAL(12,2) DEFAULT 9.9")
	exec("CREATE TABLE askxuan_diy.diy_order_item(order_id BIGINT, material_id BIGINT)")
	exec("INSERT INTO askxuan_diy.diy_order(order_no,user_id,total_fee,status,payment_status,pricing_snapshot) VALUES('D-card','20',9.9,'pending_review','pending','{}')")
	exec("INSERT INTO askxuan_diy.diy_order_item SELECT id,7 FROM askxuan_diy.diy_order WHERE order_no='D-card'")
	req := OrderRequest{OrderType: "diy_order", OrderNo: "D-card", Channel: "stripe", ExpectedCents: 990}
	for _, set := range []string{`pricing_snapshot='{"consecration":{}}'`, `pricing_snapshot='{}',creator_id='creator'`, `creator_id='',bless_fee=1`} {
		exec("UPDATE askxuan_diy.diy_order SET " + set + " WHERE order_no='D-card'")
		if _, err := s.Checkout(ctx, "20", req); err == nil {
			t.Fatal("restricted DIY accepted", set)
		}
	}
	exec("UPDATE askxuan_diy.diy_order SET bless_fee=0 WHERE order_no='D-card'")
	diy, err := s.Checkout(ctx, "20", req)
	if err != nil {
		t.Fatal(err)
	}
	if closed, e := s.CheckoutStatus(ctx, "20", diy.PaymentNo, true); e != nil || closed.Status != "closed" {
		t.Fatal(closed, e)
	}
	t.Run("DIY benefits use buyer net and verified payment mode", func(t *testing.T) {
		exec("CREATE TABLE askxuan_diy.creator_reward_policy(id BIGINT PRIMARY KEY, enabled TINYINT,kind VARCHAR(12),rate_bps INT,cap_cents INT,wait_days INT)")
		exec("INSERT INTO askxuan_diy.creator_reward_policy VALUES(1,1,'cash',500,2000,7)")
		exec("CREATE TABLE points_account(user_id VARCHAR(64) PRIMARY KEY,balance BIGINT DEFAULT 0)")
		exec("CREATE TABLE points_ledger(user_id VARCHAR(64),event_key VARCHAR(128) UNIQUE,kind VARCHAR(24),delta BIGINT,balance_after BIGINT,reference_no VARCHAR(64))")
		demo := Store{DB: db, Mock: true}
		if info, e := demo.DIYBenefits(ctx, []int64{7}); e != nil || info.Mode != "simulation" || !info.SimulatedRewards || info.EligibleMaterials || info.RateBps != 500 || info.CapCents != 2000 || info.WaitDays != 7 || !info.Enabled {
			t.Fatal(info, e)
		}
		for _, live := range []bool{false, true} {
			card, api := fixtureStripe(t)
			card.Live, api.live = live, live
			api.amount, api.total = 80600, 80600
			store := Store{Stripe: card, DB: db}
			if info, e := store.DIYBenefits(ctx, []int64{7, 42}); e != nil || info.EligibleMaterials {
				t.Fatal(info, e)
			}
			if info, e := store.DIYBenefits(ctx, []int64{7}); e != nil || info.SimulatedRewards || info.EligibleMaterials != live || info.PointsEveryCents != 10000 {
				t.Fatal(info, e)
			}
			no := fmt.Sprintf("D-copy-%t", live)
			exec(`INSERT INTO askxuan_diy.diy_order(order_no,user_id,total_fee,material_fee,status,payment_status,pricing_snapshot,source,creator_id,design_snapshot) VALUES(?,'20',806,806,'pending_review','pending','{}','design_square','21','{"rewardPublicationId":1,"rewardDesignId":2}')`, no)
			exec("INSERT INTO askxuan_diy.diy_order_item SELECT id,7 FROM askxuan_diy.diy_order WHERE order_no=?", no)
			r := OrderRequest{OrderType: "diy_order", OrderNo: no, Channel: "stripe", ExpectedCents: 80600}
			q, e := store.GrowthQuote(ctx, "20", r)
			if e != nil || !q.StripeEnabled || (q.PointsEveryCents == 10000) != live {
				t.Fatal(q, e)
			}
			started, e := store.Checkout(ctx, "20", r)
			if e != nil {
				t.Fatal(e)
			}
			api.state = "complete"
			for range 2 {
				p, e := store.CheckoutStatus(ctx, "20", started.PaymentNo, false)
				if e != nil || p.Status != "success" || (p.DIY != nil) != live || (live && (p.DIY.Points != 8 || p.DIY.AmountCents != 80600)) {
					t.Fatal(p, e)
				}
			}
			check := func(want int) {
				t.Helper()
				var got int
				if e := db.QueryRowCtx(ctx, &got, "SELECT COALESCE(SUM(balance),0) FROM points_account WHERE user_id='20'"); e != nil || got != want {
					t.Fatalf("points=%d want=%d err=%v", got, want, e)
				}
			}
			if live {
				check(8)
			} else {
				check(0)
			}
			api.refundState = "succeeded"
			if _, e := store.QueueRefund(ctx, started.PaymentNo, 806, "return"); e != nil {
				t.Fatal(e)
			}
			if e := store.Recheck(ctx, started.PaymentNo); e != nil {
				t.Fatal(e)
			}
			check(0)
		}
	})
	exec("INSERT INTO askxuan_order.shop_order(order_no,user_id,pay_amount,status,payment_expire_time) VALUES('SHOP-card','20',9.9,'pending_payment',NOW()+INTERVAL 15 MINUTE)")
	exec("INSERT INTO askxuan_order.shop_order_item SELECT id,42 FROM askxuan_order.shop_order WHERE order_no='SHOP-card'")
	req.OrderType = "shop_order"
	req.OrderNo = "SHOP-card"
	exec("INSERT INTO askxuan_order.shop_order_item SELECT id,41 FROM askxuan_order.shop_order WHERE order_no='SHOP-card'")
	if _, e := s.Checkout(ctx, "20", req); !errors.Is(e, balance.ErrUnavailable) {
		t.Fatal("mixed cart", e)
	}
	exec("DELETE FROM askxuan_order.shop_order_item WHERE product_id=41")
	q, e := s.Quote(ctx, "20", req)
	if e != nil || !q.StripeEnabled || q.MockEnabled {
		t.Fatal(q, e)
	}
	first, e := s.Checkout(ctx, "20", req)
	if e != nil {
		t.Fatal(e)
	}
	exec("UPDATE stripe_checkout SET deadline=NOW() WHERE payment_id=?", first.Id)
	if e = s.Recheck(ctx, first.PaymentNo); e != nil || f.state != "expired" {
		t.Fatal("expire", e)
	}
	started, e := s.Checkout(ctx, "20", req)
	if e != nil || started.Id == first.Id || started.Status != "pending" || started.PayURL == "" {
		t.Fatal(started, e)
	}
	again, e := s.Checkout(ctx, "20", req)
	if e != nil || again.PaymentNo != started.PaymentNo {
		t.Fatal("duplicate session", again, e)
	}
	if _, e = s.CheckoutStatus(ctx, "21", started.PaymentNo, true); e == nil {
		t.Fatal("foreign cancellation")
	}
	f.state = "complete"
	f.total = 999
	if _, e = s.CheckoutStatus(ctx, "20", started.PaymentNo, false); !errors.Is(e, balance.ErrConflict) {
		t.Fatal("price mismatch", e)
	}
	f.total = 990
	raw := []byte(fmt.Sprintf(`{"type":"checkout.session.completed","livemode":false,"data":{"object":{"id":"cs_%s","client_reference_id":"%s"}}}`, f.ref, f.ref))
	event := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: raw, Secret: c.secret})
	for range 2 {
		if e = s.StripeEvent(ctx, raw, event.Header); e != nil {
			t.Fatal(e)
		}
	}
	var state string
	if err = db.QueryRowCtx(ctx, &state, "SELECT status FROM askxuan_order.shop_order WHERE order_no='SHOP-card'"); err != nil || state != "paid" {
		t.Fatal(state, err)
	}
	if _, err = s.QueueRefund(ctx, started.PaymentNo, 1, "partial"); err == nil {
		t.Fatal("partial refund accepted")
	}
	for range 2 {
		r, e := s.QueueRefund(ctx, started.PaymentNo, 9.9, "return")
		if e != nil || r.Status != "processing" {
			t.Fatal(r, e)
		}
	}
	if err = s.Recheck(ctx, started.PaymentNo); err != nil {
		t.Fatal(err)
	}
	if r, e := s.CheckoutStatus(ctx, "20", started.PaymentNo, false); e != nil || r.Status != "refunding" {
		t.Fatal("premature completion", r, e)
	}
	f.refundState = "succeeded"
	if err = s.Recheck(ctx, started.PaymentNo); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = db.QueryRowCtx(ctx, &count, "SELECT COUNT(*) FROM event_outbox WHERE aggregate_id=? AND event_type IN ('payment.success','payment.refunded')", started.PaymentNo); err != nil || count != 2 {
		t.Fatal("outbox count", count, err)
	}
	if r, e := s.CheckoutStatus(ctx, "20", started.PaymentNo, false); e != nil || r.Status != "refunded" {
		t.Fatal(r, e)
	}
}
