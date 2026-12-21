package handler

import (
	"context"
	"errors"
	"github.com/askxuan/payment-service/internal/balance"
	"github.com/askxuan/payment-service/internal/cashier"
	"github.com/askxuan/payment-service/internal/model"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"os"

	"testing"
)

func reportPaymentDB(t *testing.T) sqlx.SqlConn {
	t.Helper()
	dsn := os.Getenv("REPORT_PAYMENT_TEST_DSN")
	if dsn == "" {
		t.Skip("isolated REPORT_PAYMENT_TEST_DSN not set")
	}
	return sqlx.NewMysql(dsn)
}
func TestMySQLReportPurchase(t *testing.T) {
	db := reportPaymentDB(t)
	ctx := context.Background()
	s := cashier.Store{DB: db, Mock: true}
	req := cashier.OrderRequest{OrderType: "ai_report", Channel: "mock", ExpectedCents: 990}
	if err := db.QueryRowCtx(ctx, &req.OrderNo, "SELECT report_no FROM askxuan_ai.ai_report WHERE user_id='9501' AND request_key='mysql-report-case' AND status='ready'"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Pay(ctx, "9502", req); err == nil {
		t.Fatal("other user charged")
	}
	for _, ch := range []string{"stripe", "balance", "demo_balance", "wechat", "alipay"} {
		bad := req
		bad.Channel = ch
		if _, err := s.Checkout(ctx, "9501", bad); !errors.Is(err, balance.ErrUnavailable) {
			t.Fatal(ch, err)
		}
	}
	if _, err := s.Pay(ctx, "9501", req); err != nil {
		t.Fatal(err)
	}
	q, err := s.Quote(ctx, "9501", req)
	if err != nil || q.Payment == nil || q.Payment.Channel != "mock" {
		t.Fatal(q, err)
	}
}

func TestMySQLReportDemoPurchase(t *testing.T) {
	s := cashier.Store{DB: reportPaymentDB(t), Mock: true}
	r := cashier.OrderRequest{OrderType: "ai_report", OrderNo: "ARfixture-demo", Channel: "mock", ExpectedCents: 990}
	for range 2 {
		p, err := s.Pay(context.Background(), "9503", r)
		if err != nil || p.Status != "success" {
			t.Fatal(p, err)
		}
	}
}

func TestMySQLReportRefund(t *testing.T) {
	db := reportPaymentDB(t)
	ctx := context.Background()
	var id int64
	if e := db.QueryRowCtx(ctx, &id, `SELECT p.id FROM payment p JOIN askxuan_ai.ai_report r ON r.report_no=p.order_no WHERE p.order_type='ai_report' AND r.user_id='9501' AND r.request_key='mysql-report-case'`); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		if _, e := model.AtomicMockRefund(ctx, db, id, 9.9, "fixture refund"); e != nil {
			t.Fatal(e)
		}
	}
	var n int
	if err := db.QueryRowCtx(ctx, &n, "SELECT COUNT(*) FROM refund WHERE payment_id=? AND status='success'", id); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if err := db.QueryRowCtx(ctx, &id, "SELECT id FROM payment WHERE order_no='ARfixture-demo' AND order_type='ai_report'"); err != nil {
		t.Fatal(err)
	}
	if _, err := model.AtomicMockRefund(ctx, db, id, 9.9, "test reversal"); err != nil {
		t.Fatal(err)
	}
}

func TestMySQLReportExistingPurchaseMatrix(t *testing.T) {
	db := reportPaymentDB(t)
	ctx := context.Background()
	s := cashier.Store{DB: db, Mock: true}
	for _, tc := range []struct {
		no      string
		cents   int64
		channel string
		valid   bool
	}{
		{"ARmatrix-0", 800, "balance", true}, {"ARmatrix-1", 800, "balance", false},
		{"ARmatrix-2", 990, "balance", false}, {"ARmatrix-3", 990, "balance", false}, {"ARmatrix-4", 990, "balance", false},
		{"ARmatrix-5", 990, "balance", true}, {"ARmatrix-6", 990, "mock", false}, {"ARmatrix-7", 990, "demo_balance", false},
		{"ARmatrix-8", 990, "demo_balance", true}, {"ARmatrix-9", 990, "wechat", true},
	} {
		t.Run(tc.no, func(t *testing.T) {
			req := cashier.OrderRequest{OrderType: "ai_report", OrderNo: tc.no, ExpectedCents: tc.cents, Channel: tc.channel}
			q, e := s.GrowthQuote(ctx, "matrix-owner", req)
			if !tc.valid {
				if !errors.Is(e, balance.ErrConflict) {
					t.Fatal("invalid purchase accepted", q, e)
				}
				return
			}
			if e != nil || q.Payment == nil || q.Cents != tc.cents || q.Pricing != nil {
				t.Fatal("old paid amount repriced", q, e)
			}
		})
	}
}
