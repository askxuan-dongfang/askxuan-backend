package cashier

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/askxuan/payment-service/internal/balance"
	"github.com/google/uuid"
	"github.com/stripe/stripe-go/v84/webhook"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func TestGardenChoices(t *testing.T) {
	c, _ := fixtureStripe(t)
	s := Store{Stripe: c}
	if s.gardenMode() != "" {
		t.Fatal("an unconfigured checkout cannot take garden orders")
	}
	c.GardenSKUs = []string{"lamp_month"}
	if items := s.gardenCatalog(); len(items) != 1 || items[0].Cents != 499 || s.gardenMode() != "stripe_test" {
		t.Fatal(items)
	}
	c.Live = true
	if s.gardenMode() != "stripe_live" {
		t.Fatal("not live")
	}
	s.Mock = true
	if s.gardenMode() != "" {
		t.Fatal("ambiguous mode")
	}
	s = Store{Mock: true}
	for _, r := range []GardenRequest{
		{SKU: "lamp_month", Site: 21, Details: GardenDetails{Visibility: "link"}},
		{SKU: "memory_year", Site: 21, Details: GardenDetails{Name: "匿名", Subject: "pet", Remind: true}},
		{SKU: "lamp_month", Site: 21, Details: GardenDetails{Visibility: "wall"}},
		{SKU: "rosewood", Site: 21, Details: GardenDetails{Visibility: "public"}},
		{SKU: "lamp_year", Site: 1},
	} {
		r.RequestID = uuid.NewString()
		if _, e := s.CreateGarden(context.Background(), "test", r); e == nil {
			t.Fatal(r)
		}
	}
}

func checkGardenExhibition(t *testing.T, db sqlx.SqlConn) {
	ctx := context.Background()
	mock := Store{Mock: true, DB: db}
	c, f := fixtureStripe(t)
	c.GardenSKUs = []string{"lamp_month", "memory_year"}
	c.GardenAdaptivePricing = true
	card := Store{Stripe: c, DB: db}
	f.garden = true
	const owner = "garden-devotee"
	const friend = "garden-visitor"
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	getOrders := func(s Store) []GardenOrder {
		t.Helper()
		list, e := s.Garden(ctx, owner)
		must(e)
		return list["orders"].([]GardenOrder)
	}
	scene := func(s Store, site int) []GardenDisplay {
		t.Helper()
		list, e := s.GardenHall(ctx, friend, site)
		must(e)
		return list.Displays
	}
	action := func(s Store, no, key string) error {
		return s.ChangeGarden(ctx, owner, GardenRequest{Action: key, OrderNo: no})
	}
	makeOrder := func(s Store, sku, scope string) OrderRequest {
		t.Helper()
		req := GardenRequest{SKU: sku, Site: 24, Hall: 1, RequestID: uuid.NewString(), Details: GardenDetails{Visibility: scope, By: "善友", Caption: "愿平安"}}
		if sku == "memory_year" {
			req.Details.Subject = "person"
			req.Details.Name = "旧友"
			req.Details.Born = "1991-02-02"
			req.Details.Died = "2024-03-01"
			req.Details.Remind = true
		}
		no, e := s.CreateGarden(ctx, owner, req)
		must(e)
		return OrderRequest{OrderType: "garden_order", OrderNo: no, ExpectedCents: getOrders(s)[0].Cents, Channel: map[bool]string{true: "mock", false: "stripe"}[s.Mock]}
	}
	private := makeOrder(mock, "lamp_month", "")
	if _, e := card.Checkout(ctx, owner, OrderRequest{OrderType: "garden_order", OrderNo: private.OrderNo, ExpectedCents: 499, Channel: "stripe"}); !errors.Is(e, balance.ErrUnavailable) {
		t.Fatal("mock order sent to card", e)
	}
	_, e := mock.Pay(ctx, owner, private)
	must(e)
	if len(scene(mock, 24)) != 0 {
		t.Fatal("private lamp published")
	}
	wall := makeOrder(mock, "memory_year", "public")
	if len(scene(mock, 24)) != 0 {
		t.Fatal("pending tablet exposed")
	}
	_, e = mock.Pay(ctx, owner, wall)
	must(e)
	if len(scene(mock, 24)) != 1 || len(scene(mock, 21)) != 0 {
		t.Fatal("wrong location")
	}
	row := scene(mock, 24)[0]
	raw, _ := json.Marshal(row)
	if row.Details.Name != "旧友" || row.Mine || row.Incense > 0 || !getOrders(mock)[0].Reminders {
		t.Fatal(row)
	}
	for _, secret := range []string{owner, "1991-02", "2024-03", "orderNo", wall.OrderNo, "amountCents", "reminder"} {
		if strings.Contains(string(raw), secret) {
			t.Fatal("private field exposed", secret)
		}
	}
	visit := func(key string) (GardenDisplay, error) {
		return mock.GardenVisit(ctx, friend, GardenVisit{ID: key, Action: "incense"})
	}
	for i := 0; i < 2; i++ {
		v, err := visit(row.ID)
		must(err)
		if v.Incense != 1 {
			t.Fatal(v)
		}
	}
	if mock.ChangeGarden(ctx, friend, GardenRequest{OrderNo: wall.OrderNo, Action: "hide"}) == nil {
		t.Fatal("another user withdrew a tablet")
	}
	must(action(mock, wall.OrderNo, "link"))
	if len(scene(mock, 24)) != 0 {
		t.Fatal("link-only tablet exposed")
	}
	if _, e = visit(row.ID); e == nil {
		t.Fatal("withdrawn link still active")
	}
	linked := getOrders(mock)[0]
	if _, e = visit(linked.PublicID); e != nil {
		t.Fatal(e)
	}
	must(action(mock, wall.OrderNo, "silence"))
	if getOrders(mock)[0].Reminders {
		t.Fatal("reminder still active")
	}
	must(action(mock, wall.OrderNo, "refund"))
	if _, e = visit(linked.PublicID); e == nil {
		t.Fatal("refunded link still active")
	}
	expired := makeOrder(mock, "memory_year", "link")
	_, e = mock.Pay(ctx, owner, expired)
	must(e)
	expires := getOrders(mock)[0].PublicID
	_, e = db.ExecCtx(ctx, "UPDATE garden_order SET valid_until=NOW() WHERE order_no=?", expired.OrderNo)
	must(e)
	if _, e = visit(expires); e == nil {
		t.Fatal("expired tablet still active")
	}
	if e = action(mock, expired.OrderNo, "publish"); e == nil {
		t.Fatal("expired tablet published")
	}
	req := makeOrder(card, "lamp_month", "public")
	f.total = req.ExpectedCents
	f.amount = f.total
	q, e := card.Quote(ctx, owner, req)
	must(e)
	if !q.StripeEnabled || q.MockEnabled {
		t.Fatal(q)
	}
	fake := req
	fake.Channel = "mock"
	if _, e = mock.Pay(ctx, owner, fake); e == nil {
		t.Fatal("card checkout accepted mock")
	}
	paid, e := card.Checkout(ctx, owner, req)
	must(e)
	if paid.PayURL == "" || paid.Status != "pending" {
		t.Fatal(paid)
	}
	if action(card, req.OrderNo, "cancel") == nil {
		t.Fatal("cancelled a payment in progress")
	}
	if len(scene(card, 24)) != 0 {
		t.Fatal("pending checkout granted rights")
	}
	c.Live = true
	if _, e = card.CheckoutStatus(ctx, owner, paid.PaymentNo, false); e == nil {
		t.Fatal("test mode changed to live")
	}
	c.Live = false
	f.state = "complete"
	payload := []byte(fmt.Sprintf(`{"type":"checkout.session.completed","livemode":false,"data":{"object":{"id":"cs_%s","client_reference_id":"%s"}}}`, f.ref, f.ref))
	event := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: payload, Secret: c.secret})
	for i := 0; i < 2; i++ {
		must(card.StripeEvent(ctx, payload, event.Header))
	}
	receipt, e := card.CheckoutStatus(ctx, owner, paid.PaymentNo, false)
	must(e)
	if receipt.Status != "success" || receipt.GardenOrderNo != req.OrderNo {
		t.Fatal(receipt)
	}
	if got := scene(card, 24); len(got) != 1 || got[0].SKU != "lamp_month" || got[0].Expires <= got[0].Paid {
		t.Fatal(got)
	}
	if len(scene(mock, 24)) != 0 {
		t.Fatal("stripe test lamp in mock room")
	}
	if action(card, req.OrderNo, "refund") == nil {
		t.Fatal("card self-refund")
	}
	_, e = card.QueueRefund(ctx, paid.PaymentNo, 4.99, "fixture")
	must(e)
	f.refundState = "succeeded"
	must(card.Recheck(ctx, paid.PaymentNo))
	if len(scene(card, 24)) != 0 || getOrders(card)[0].Status != "refunded" {
		t.Fatal("refund did not revoke the lamp")
	}
}
