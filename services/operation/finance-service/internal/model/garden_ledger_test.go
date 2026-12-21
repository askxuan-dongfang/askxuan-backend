package model

import (
	"context"
	"os"
	"regexp"
	"testing"

	"github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// Runs in a disposable MySQL instance after the cashier suite, including both
// mock and Stripe test-mode orders. All live flags below are synthetic rows.
func TestGardenReceiptsMySQL(t *testing.T) {
	dsn := os.Getenv("GARDEN_LEDGER_MYSQL_TEST")
	if dsn == "" || os.Getenv("WALLET_TEST_ISOLATED") != "1" {
		t.Skip("isolated cashier database needed")
	}
	logx.Disable()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	config, err := mysql.ParseDSN(dsn)
	must(err)
	if config.DBName != "askxuan_payment" {
		t.Fatal("use the disposable cashier database")
	}
	admin := sqlx.NewMysql(dsn)
	exec := func(q string, args ...any) { t.Helper(); _, e := admin.ExecCtx(ctx, q, args...); must(e) }
	exec("CREATE DATABASE askxuan_garden_finance_test")
	config.DBName = "askxuan_garden_finance_test"
	isolated := sqlx.NewMysql(config.FormatDSN())
	ddl, err := os.ReadFile("../../../../../db/init.sql")
	must(err)
	for _, table := range []string{"finance_log", "finance_transaction", "finance_ledger_entry"} {
		pattern := "(?s)CREATE TABLE IF NOT EXISTS " + "`" + table + "`" + " \\(.*?;"
		statement := regexp.MustCompile(pattern).FindString(string(ddl))
		if statement == "" {
			t.Fatal("missing table", table)
		}
		_, err = isolated.ExecCtx(ctx, statement)
		must(err)
		_, err = isolated.ExecCtx(ctx, "CREATE TABLE demo_"+table+" LIKE "+table)
		must(err)
	}
	exec("CREATE USER 'test_book'@'%' IDENTIFIED BY 'local-fixture-only'")
	exec("GRANT ALL ON askxuan_garden_finance_test.* TO 'test_book'@'%'")
	exec("GRANT SELECT ON askxuan_payment.payment TO 'test_book'@'%'")
	exec("GRANT SELECT (payment_id,live_mode) ON askxuan_payment.stripe_checkout TO 'test_book'@'%'")
	config.User, config.Passwd = "test_book", "local-fixture-only"
	old := db
	Configure(sqlx.NewMysql(config.FormatDSN()))
	t.Cleanup(func() { db = old })
	// Use exact payment/order pairs from the payment-service integration tests.
	for _, channel := range []string{"mock", "stripe"} {
		var row struct {
			Number string  `db:"payment_no"`
			Order  string  `db:"order_no"`
			Amount float64 `db:"amount"`
		}
		err = admin.QueryRowCtx(ctx, &row, "SELECT payment_no,order_no,amount FROM payment WHERE order_type='garden_order' AND status='refunded' AND channel=? LIMIT 1", channel)
		must(err)
		receipt := PaymentReceipt{PaymentNo: row.Number, SourceType: "garden_order", SourceNo: row.Order, Amount: row.Amount}
		for i := 0; i < 2; i++ {
			must(RecordPlatformReceipt(ctx, receipt))
			must(RecordPlatformRefund(ctx, receipt))
		}
	}
	exec("INSERT INTO payment(payment_no,user_id,order_type,order_no,amount,channel,status) VALUES('P-L','test','garden_order','G-L',4.99,'stripe','success')")
	receipt := PaymentReceipt{PaymentNo: "P-L", SourceType: "garden_order", SourceNo: "G-L", Amount: 4.99}
	if RecordPlatformReceipt(ctx, receipt) == nil {
		t.Fatal("unverified card event")
	}
	exec("INSERT INTO stripe_checkout(payment_id,live_mode,gross_cents,deadline) SELECT id,1,499,NOW() FROM payment WHERE payment_no='P-L'")
	wrong := receipt
	wrong.Amount = 5
	if RecordPlatformReceipt(ctx, wrong) == nil {
		t.Fatal("amount mismatch")
	}
	must(RecordPlatformReceipt(ctx, receipt))
	must(RecordPlatformReceipt(ctx, receipt))
	if RecordPlatformRefund(ctx, receipt) == nil {
		t.Fatal("unconfirmed refund")
	}
	exec("UPDATE payment SET status='refunded' WHERE payment_no='P-L'")
	must(RecordPlatformRefund(ctx, receipt))
	must(RecordPlatformRefund(ctx, receipt))
	for prefix, expected := range map[string]int{"demo_": 4, "": 2} {
		var income, other, unbalanced int
		must(db.QueryRowCtx(ctx, &income, "SELECT COUNT(*) FROM "+prefix+"finance_ledger_entry WHERE account_code='garden_income'"))
		must(db.QueryRowCtx(ctx, &other, "SELECT COUNT(*) FROM "+prefix+"finance_ledger_entry WHERE account_code NOT IN ('garden_income','platform_cash')"))
		must(db.QueryRowCtx(ctx, &unbalanced, "SELECT COUNT(*) FROM (SELECT transaction_id FROM "+prefix+"finance_ledger_entry GROUP BY transaction_id HAVING ABS(SUM(IF(direction='debit',amount,-amount)))>0.001) x"))
		if income != expected || other != 0 || unbalanced != 0 {
			t.Fatal(prefix, income, other, unbalanced)
		}
	}
}
