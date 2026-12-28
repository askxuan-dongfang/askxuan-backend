package cashier

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/askxuan/payment-service/internal/model"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// The preceding publication test creates an approved mock original, copies
// its immutable style for a second user and performs a real server checkout.
func TestPublishedSimulationMySQL(t *testing.T) {
	dsn := os.Getenv("DIY_PUBLICATION_TEST_DSN")
	if dsn == "" {
		t.Skip("run scripts/test-diy-publication.sh")
	}
	if os.Getenv("DIY_PUBLICATION_TEST_ISOLATED") != "1" || !strings.Contains(dsn, "tcp(127.0.0.1:") || !strings.Contains(dsn, "/askxuan_diy?") {
		t.Fatal("disposable localhost only")
	}
	logx.Disable()
	ctx := context.Background()
	db := sqlx.NewMysql(strings.Replace(dsn, "/askxuan_diy?", "/askxuan_payment?", 1))
	s := Store{Mock: true, DB: db}
	const buyer, creator = "991102", "991101"
	req := OrderRequest{OrderType: "diy_order", OrderNo: "DEMO-LINK-991102", Channel: "mock", ExpectedCents: 20000}
	get := func(user, kind string, id int64) SimulationHistory {
		t.Helper()
		out, e := s.SimulationHistory(ctx, user, kind, id, 1)
		if e != nil {
			t.Fatal(e)
		}
		return out
	}
	if get(creator, "creator", 0).Total != 0 {
		t.Fatal("unpaid reward")
	}
	if _, e := s.Checkout(ctx, creator, req); e == nil {
		t.Fatal("foreign payment")
	}
	quote, e := s.Quote(ctx, buyer, req)
	if e != nil || !quote.MockEnabled || quote.PointsEveryCents != 10000 {
		t.Fatal(quote, e)
	}
	var pay CheckoutResult
	for range 2 {
		pay, e = s.Checkout(ctx, buyer, req)
		if e != nil || pay.Status != "success" || pay.SimulatedPoints == nil || *pay.SimulatedPoints != 2 {
			t.Fatal(pay, e)
		}
	}
	var state string
	if e := db.QueryRowCtx(ctx, &state, "SELECT status FROM askxuan_diy.diy_order WHERE order_no=?", req.OrderNo); e != nil || state != "pending_review" {
		t.Fatalf("must settle before shipment or review: %s %v", state, e)
	}
	b := get(buyer, "points", 0)
	a := get(creator, "creator", 0)
	if b.Total != 1 || b.Points != 2 || b.RewardCents != 0 || a.Total != 1 || a.Orders != 1 || a.RewardCents != 1000 || a.Points != 0 || len(a.List) != 1 || a.List[0].OrderNo != "" {
		t.Fatal(b, a)
	}
	designID := a.List[0].DesignID
	if designID < 1 || get(creator, "creator", designID).RewardCents != 1000 || get(buyer, "creator", designID).Total != 0 || get(creator, "points", 0).Total != 0 {
		t.Fatal("cross-user attribution")
	}
	if _, e := s.SimulationHistory(ctx, buyer, "points", designID, 1); e == nil {
		t.Fatal("points filter accepted design")
	}
	for _, q := range []string{
		"SELECT COUNT(*) FROM points_payment_award WHERE user_id='991102'",
		"SELECT COUNT(*) FROM points_ledger WHERE user_id='991102'",
		"SELECT COUNT(*) FROM askxuan_diy.creator_reward WHERE creator_id='991101'",
		"SELECT COUNT(*) FROM askxuan_diy.creator_cash_account WHERE user_id='991101'",
		"SELECT COUNT(*) FROM askxuan_diy.creator_cash_ledger WHERE user_id='991101'",
	} {
		var n int
		if e := db.QueryRowCtx(ctx, &n, q); e != nil || n != 0 {
			t.Fatal("simulation touched real ledger", q, n, e)
		}
	}
	for range 2 {
		if _, e := model.AtomicMockRefund(ctx, db, pay.Id, 200, "simulation test"); e != nil {
			t.Fatal(e)
		}
	}
	b = get(buyer, "points", 0)
	a = get(creator, "creator", designID)
	if b.Points != 0 || b.List[0].ReversedPoints != 2 || a.Orders != 0 || a.RewardCents != 0 || !a.List[0].Refunded || a.Total != 1 {
		t.Fatal(b, a)
	}
	t.Log("approved publication → unchanged copy → mock payment: 2 simulated points and 1000 cents immediately, no real balances, replay safe, refunded once")
}

func testSimulationLedger(t *testing.T, db sqlx.SqlConn) {
	ctx := context.Background()
	s := Store{DB: db, Mock: true}
	buy := func(no, owner string, paid int64, snapshot string) CheckoutResult {
		t.Helper()
		_, e := db.ExecCtx(ctx, `INSERT INTO askxuan_diy.diy_order(order_no,user_id,total_fee,status,payment_status,pricing_snapshot) VALUES(?,?,?/100,'pending_review','pending',?)`, no, owner, paid, snapshot)
		if e != nil {
			t.Fatal(e)
		}
		r := OrderRequest{OrderNo: no, OrderType: "diy_order", Channel: "mock", ExpectedCents: paid}
		p, e := s.Checkout(ctx, owner, r)
		if e != nil {
			t.Fatal(e)
		}
		return p
	}
	read := func(user, kind string) SimulationHistory {
		t.Helper()
		h, e := s.SimulationHistory(ctx, user, kind, 0, 1)
		if e != nil {
			t.Fatal(e)
		}
		return h
	}
	if read("20", "points").Total != 0 {
		t.Fatal("test or live card leaked to simulated account")
	}
	const offer = `{"simulatedReward":{"creatorId":"artist","designId":33,"publicationId":44,"baseCents":80600,"amountCents":2000}}`
	p := buy("S-CAP", "buyer", 80600, offer)
	if p.SimulatedPoints == nil || *p.SimulatedPoints != 8 {
		t.Fatal(p)
	}
	buy("S-SELF", "artist", 80600, offer)
	if h := read("artist", "creator"); h.Orders != 1 || h.RewardCents != 2000 {
		t.Fatal("self or cap", h)
	}
	if _, e := model.AtomicMockRefund(ctx, db, p.Id, 11, "partial refund"); e != nil {
		t.Fatal(e)
	}
	if h := read("buyer", "points"); h.Points != 7 || h.List[0].ReversedPoints != 1 {
		t.Fatal("partial refund", h)
	}
	if h := read("artist", "creator"); h.RewardCents != 0 || h.Orders != 0 {
		t.Fatal("rebate survived refund", h)
	}
	if n := buy("S-SMALL", "small", 9999, `{}`).SimulatedPoints; n == nil || *n != 0 {
		t.Fatal("threshold", n)
	}
	if h := read("small", "points"); h.Total != 0 {
		t.Fatal("zero-value grant", h)
	}
	if h := read("artist", "points"); h.Points != 8 {
		t.Fatal("self purchase should still earn demo points", h)
	}
	if _, e := s.SimulationHistory(ctx, "", "creator", 0, 1); e == nil {
		t.Fatal("anonymous history")
	}
	if _, e := s.SimulationHistory(ctx, "buyer", "owner", 0, 1); e == nil {
		t.Fatal("unknown kind")
	}
	if simulatedPurchase("garden_order", "GARDEN-1") || simulatedPurchase("shop_order", "EXO-test") {
		t.Fatal("excluded orders")
	}
}
