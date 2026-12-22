package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/askxuan/diy-service/internal/model"
	"github.com/askxuan/diy-service/internal/mq"
	"github.com/askxuan/diy-service/internal/svc"
	"github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/require"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// Run through scripts/test-diy-publication.sh. Only the fixture writer is root.
// The event handler has the same read-only payment grants as the service.
func TestReviewPolicyMySQL(t *testing.T) {
	if os.Getenv("DIY_PUBLICATION_TEST_ISOLATED") != "1" {
		t.Skip("requires isolated local MySQL")
	}
	rootDSN, appDSN := os.Getenv("DIY_PUBLICATION_TEST_DSN"), os.Getenv("DIY_PUBLICATION_APP_TEST_DSN")
	root, err := mysql.ParseDSN(rootDSN)
	require.NoError(t, err)
	app, err := mysql.ParseDSN(appDSN)
	require.NoError(t, err)
	require.True(t, root.Net == "tcp" && strings.HasPrefix(root.Addr, "127.0.0.1:") && app.Net == "tcp" && app.Addr == root.Addr)
	require.Equal(t, "askxuan_diy", root.DBName)
	require.Equal(t, root.DBName, app.DBName)
	require.Equal(t, "diy_publication_app", app.User)
	ctx := context.Background()
	db, rw := sqlx.NewMysql(appDSN), sqlx.NewMysql(rootDSN)
	orders := model.NewDiyOrderModel(db)
	handle := handlePaymentNotify(ctx, &svc.ServiceContext{DB: db, CreatorEarningModel: model.NewCreatorEarningModel(db)})
	exec := func(q string, args ...any) { t.Helper(); _, e := rw.ExecCtx(ctx, q, args...); require.NoError(t, e) }
	policy := func(on bool) {
		t.Helper()
		require.NoError(t, model.SetMockReview(ctx, db, on, 9))
		got, e := model.MockReviewEnabled(ctx, db)
		require.NoError(t, e)
		require.Equal(t, on, got)
	}
	enabled, err := model.MockReviewEnabled(ctx, db)
	require.NoError(t, err)
	require.False(t, enabled)
	mat, err := model.NewMaterialModel(db).Insert(ctx, &model.Material{Name: "审核测试", Spec: "10mm", UnitPrice: 20, Stock: 100, Category: "main_bead", Status: model.MaterialStatusOnShelf})
	require.NoError(t, err)
	design, err := model.NewDiyDesignModel(db).Insert(ctx, &model.DiyDesign{
		UserId: "405", Name: "青玉手串", TotalPrice: 20,
		DesignData: fmt.Sprintf(`{"version":2,"wristSizeMm":160,"fitAllowanceMm":8,"beads":[{"materialId":%d,"spec":"10mm","unitPrice":20}]}`, mat.Id),
	})
	require.NoError(t, err)
	makeOrder := func(channel string) *model.DiyOrder {
		t.Helper()
		result, e := model.CreatePricedOrder(ctx, db, orders, model.NewDiyOrderItemModel(db), model.PricedOrderInput{
			Design: design, UserId: design.UserId, Source: "custom", AddressId: 1,
			Items: []model.PricedOrderItemInput{{MaterialId: mat.Id, Spec: "10mm", Quantity: 1, SnapshotUnitPrice: 20}},
		})
		require.NoError(t, e)
		order := result.Order
		exec("UPDATE diy_order SET payment_status='success' WHERE id=?", order.Id)
		exec("INSERT INTO askxuan_payment.payment(payment_no,user_id,order_type,order_no,amount,channel,status,trade_no) VALUES(?,?,'diy_order',?,20,?,'success',?)", order.OrderNo, order.UserId, order.OrderNo, channel, "SIM-"+order.OrderNo)
		return order
	}
	notify := func(o *model.DiyOrder, channel, want string) {
		t.Helper()
		body, _ := json.Marshal(mq.PaymentNotify{OrderType: "diy_order", Action: "success", OrderNo: o.OrderNo, UserId: o.UserId, PaymentNo: o.OrderNo, Channel: channel, Amount: 20})
		require.NoError(t, handle(body))
		after, e := orders.FindOne(ctx, o.Id)
		require.NoError(t, e)
		require.Equal(t, want, after.Status)
	}
	old := makeOrder("mock")
	notify(old, "mock", "pending_review")
	policy(true)
	notify(old, "mock", "pending_review")
	fresh := makeOrder("mock")
	policy(true)
	notify(fresh, "mock", "in_making")
	notify(fresh, "mock", "in_making")
	var stock int
	require.NoError(t, db.QueryRowCtx(ctx, &stock, "SELECT stock FROM material WHERE id=?", mat.Id))
	require.Equal(t, 98, stock, "two orders reserved one bead each; review does not deduct stock")
	var status string
	require.NoError(t, db.QueryRowCtx(ctx, &status, "SELECT status FROM diy_design WHERE id=?", design.Id))
	require.Equal(t, "private", status, "review must not publish the design")
	for _, channel := range []string{"stripe", "balance", "wechat", "alipay", "demo_balance"} {
		real := makeOrder(channel)
		notify(real, channel, "pending_review")
		notify(real, "mock", "pending_review")
	}
	for _, statement := range []string{
		"UPDATE askxuan_payment.payment SET amount=19 WHERE order_no=?",
		"UPDATE askxuan_payment.payment SET user_id='other' WHERE order_no=?",
		"UPDATE askxuan_payment.payment SET trade_no='unknown' WHERE order_no=?",
		"UPDATE askxuan_payment.payment SET status='pending' WHERE order_no=?",
		"UPDATE diy_order SET pricing_snapshot='{}' WHERE order_no=?",
		"UPDATE diy_order SET price_changed=1 WHERE order_no=?",
		"UPDATE diy_order SET design_snapshot='{}' WHERE order_no=?",
		"INSERT INTO askxuan_payment.refund(refund_no,payment_id,amount,status) SELECT payment_no,id,20,'pending' FROM askxuan_payment.payment WHERE order_no=?",
		"INSERT INTO askxuan_payment.payment(payment_no,user_id,order_type,order_no,amount,channel,status) SELECT CONCAT('R',payment_no),user_id,order_type,order_no,amount,'stripe','success' FROM askxuan_payment.payment WHERE order_no=?",
	} {
		o := makeOrder("mock")
		exec(statement, o.OrderNo)
		notify(o, "mock", "pending_review")
	}
	unpaid := makeOrder("mock")
	exec("UPDATE diy_order SET payment_status='pending' WHERE id=?", unpaid.Id)
	ok, err := model.AutoReviewMockOrder(ctx, db, unpaid.OrderNo, unpaid.OrderNo)
	require.NoError(t, err)
	require.False(t, ok)
	waiting, _, err := orders.FindListAdmin(ctx, "pending_payment", 1, 100)
	require.NoError(t, err)
	require.NotEmpty(t, waiting)
	for _, o := range waiting {
		require.Equal(t, "pending", o.PaymentStatus)
	}
	review, _, err := orders.FindListAdmin(ctx, "pending_review", 1, 100)
	require.NoError(t, err)
	require.NotEmpty(t, review)
	for _, o := range review {
		require.Equal(t, "success", o.PaymentStatus)
	}
	delayed := makeOrder("mock")
	policy(false)
	notify(delayed, "mock", "pending_review")
	policy(true)
	notify(delayed, "mock", "pending_review")
	policy(false)
}
