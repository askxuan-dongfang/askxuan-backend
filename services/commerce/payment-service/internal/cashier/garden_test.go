package cashier

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/askxuan/payment-service/internal/balance"
	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func TestGardenSimulationOnly(t *testing.T) {
	ctx := context.Background()
	items := map[string]bool{}
	sum := int64(0)
	for _, item := range gardenProducts {
		if items[item.SKU] || item.Cents <= 0 || item.Days < 0 {
			t.Fatal(item)
		}
		if item.Category == "support" && !strings.HasPrefix(item.Title, "支持问玄·十方 · ") {
			t.Fatal("unexpected support label", item.Title)
		}
		items[item.SKU] = true
		sum += item.Cents
	}
	if len(items) != 23 || sum != 23381 {
		t.Fatal("unexpected simulation catalog", len(items), sum)
	}
	s := Store{Stripe: &Stripe{}}
	r := GardenRequest{RequestID: uuid.NewString(), SKU: "tea", Site: 0}
	if _, err := s.CreateGarden(ctx, "tester", r); !errors.Is(err, balance.ErrUnavailable) {
		t.Fatal(err)
	}
	if _, err := s.Checkout(ctx, "tester", OrderRequest{OrderType: "garden_order", Channel: "stripe"}); !errors.Is(err, balance.ErrUnavailable) {
		t.Fatal(err)
	}
	s = Store{Mock: true}
	r.Site, r.Hall = 28, 3
	if _, err := s.CreateGarden(ctx, "tester", r); err == nil {
		t.Fatal("invalid hall accepted")
	}
	r.Site, r.Hall, r.SKU = 0, 0, "memory_year"
	if _, err := s.CreateGarden(ctx, "tester", r); err == nil {
		t.Fatal("missing memorial name")
	}
}

func checkGardenPayments(t *testing.T, db sqlx.SqlConn) {
	ctx := context.Background()
	ddl, err := os.ReadFile("../../../../../scripts/db/20261217_garden_simulation.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecCtx(ctx, string(ddl)); err != nil {
		t.Fatal(err)
	}
	schema, err := os.ReadFile("../../../../../scripts/db/20261218_garden_exhibit.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range strings.Split(string(schema), ";") {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if _, err := db.ExecCtx(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	s := Store{DB: db, Mock: true}
	for _, item := range gardenProducts {
		t.Run(item.SKU, func(t *testing.T) {
			req := GardenRequest{SKU: item.SKU, Site: 21, Hall: 1, RequestID: uuid.NewString()}
			if item.Category == "memory" {
				req.Details = GardenDetails{Subject: "pet", Name: "测试"}
			}
			no, err := s.CreateGarden(ctx, "garden-owner", req)
			if err != nil {
				t.Fatal(err)
			}
			retry, err := s.CreateGarden(ctx, "garden-owner", req)
			if err != nil || retry != no {
				t.Fatal(err, retry)
			}
			buy := OrderRequest{OrderNo: no, OrderType: "garden_order", Channel: "mock", ExpectedCents: item.Cents}
			invalid := buy
			invalid.ExpectedCents++
			if _, e := s.Pay(ctx, "garden-owner", invalid); e == nil {
				t.Fatal("price changed")
			}
			p, e := s.Pay(ctx, "garden-owner", buy)
			if e != nil {
				t.Fatal(e)
			}
			again, e := s.Pay(ctx, "garden-owner", buy)
			if e != nil || p.Id != again.Id {
				t.Fatal(e)
			}
			req.OrderNo, req.Action = no, "refund"
			if s.ChangeGarden(ctx, "other", req) == nil {
				t.Fatal("wrong owner")
			}
			for range 2 {
				if e = s.ChangeGarden(ctx, "garden-owner", req); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
	// An earlier purchase must display the new brand while keeping its stored receipt intact.
	if _, err = db.ExecCtx(ctx, "UPDATE garden_order SET title='原始收据' WHERE user_id='garden-owner' AND sku='support_3'"); err != nil {
		t.Fatal(err)
	}
	catalog, err := s.Garden(ctx, "garden-owner")
	if err != nil {
		t.Fatal(err)
	}
	var displayed string
	for _, order := range catalog["orders"].([]GardenOrder) {
		if order.SKU == "support_3" {
			displayed = order.Title
		}
	}
	var stored string
	err = db.QueryRowCtx(ctx, &stored, "SELECT title FROM garden_order WHERE user_id='garden-owner' AND sku='support_3'")
	if err != nil || displayed != "支持问玄·十方 · 三元" || stored != "原始收据" {
		t.Fatal(err, displayed, stored)
	}
	var count int
	err = db.QueryRowCtx(ctx, &count, "SELECT COUNT(*) FROM garden_order WHERE user_id='garden-owner' AND status='refunded' AND equipped=0")
	if err != nil || count != len(gardenProducts) {
		t.Fatal(err, count)
	}
}
