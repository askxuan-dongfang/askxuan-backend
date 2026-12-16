package model

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func TestQuotaMySQL(t *testing.T) {
	dsn := os.Getenv("AI_RUNTIME_TEST_DSN")
	if dsn == "" {
		t.Skip("requires disposable ai_runtime_test_* database")
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil || !strings.HasPrefix(cfg.DBName, "ai_runtime_test_") {
		t.Fatal("requires disposable database")
	}
	cfg.MultiStatements = true
	raw, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	exec := func(q string, args ...any) { t.Helper(); _, err := raw.Exec(q, args...); must(err) }
	source, err := os.ReadFile("../../../../../db/init.sql")
	must(err)
	migration, err := os.ReadFile("../../../../../scripts/db/20261216_ai_quota.sql")
	must(err)
	for _, table := range []string{"ai_quota_policy", "ai_quota_member", "ai_quota_spend", "ai_usage_counter", "ai_usage_log", "ai_session", "ai_message"} {
		exec("DROP TABLE IF EXISTS " + table)
		defer raw.Exec("DROP TABLE IF EXISTS " + table)
		if strings.HasPrefix(table, "ai_quota_") {
			continue
		}
		start := strings.Index(string(source), "CREATE TABLE IF NOT EXISTS `"+table+"`")
		if start < 0 {
			t.Fatal(table)
		}
		exec(strings.SplitN(string(source)[start:], ";", 2)[0])
	}
	exec(strings.ReplaceAll(string(migration), "askxuan_ai.", ""))
	exec(strings.ReplaceAll(string(migration), "askxuan_ai.", ""))
	db := sqlx.NewSqlConnFromDB(raw, sqlx.WithAcceptable(QuotaRejection))
	ctx := context.Background()
	store := NewConversationModel(db)
	now := time.Now()
	var sessions []int64
	for i := 0; i < 20; i++ {
		r, _, e := store.CreateSession(ctx, "100", "general", "auto", "v3", "", "", "", "")
		must(e)
		sessions = append(sessions, r.Id)
	}
	p, e := ReadQuotaPolicy(ctx, db)
	must(e)
	p.ChatMinute = 100
	p.ChartMinute = 2
	must(SaveQuotaPolicy(ctx, db, p, "123"))
	if e = SaveQuotaPolicy(ctx, db, p, "123"); !errors.Is(e, ErrQuotaChanged) {
		t.Fatal(e)
	}
	// Calculate a chart first so the daily assertion also verifies independent counters.
	must(AcquireChart(ctx, db, "100"))
	if _, e = store.CreateTurn(ctx, sessions[0], 0, "100", "写一个 Python 脚本", "", "", ""); !errors.Is(e, ErrOffTopic) {
		t.Fatal(e)
	}
	count := func(gift int64, n int) int {
		t.Helper()
		var g sync.WaitGroup
		outcomes := make(chan error, n)
		for i := 0; i < n; i++ {
			g.Add(1)
			go func(id int64) {
				defer g.Done()
				_, e := store.CreateTurn(ctx, id, gift, "100", "这段关系接下来怎么走？", "", "", "")
				outcomes <- e
			}(sessions[i])
		}
		g.Wait()
		close(outcomes)
		ok := 0
		for e := range outcomes {
			if e == nil {
				ok++
			} else if !errors.Is(e, ErrChatDay) {
				t.Fatal(e)
			}
		}
		return ok
	}
	if n := count(0, 4); n != 4 {
		t.Fatal(n)
	}
	if n := count(0, 20); n != 1 {
		t.Fatal("remaining credit", n)
	}
	if n := count(55, 12); n != 5 {
		t.Fatal("gift", n)
	}
	if n := count(56, 6); n != 5 {
		t.Fatal("second gift", n)
	}
	b, e := ReadBalance(ctx, db, "100", 55, now)
	must(e)
	if b.DailyRequests != 5 || b.ReportUsed != 5 {
		t.Fatalf("balance %+v", b)
	}
	exec("INSERT INTO ai_quota_member(user_id,expires_at,updated_by) VALUES('100',?,'123')", now.Unix()+3600)
	if n := count(55, 20); n != 20 {
		t.Fatal(n)
	}
	if n := count(55, 10); n != 5 {
		t.Fatal(n)
	}
	exec("UPDATE ai_quota_member SET expires_at=0 WHERE user_id='100'")
	if n := count(0, 1); n != 0 {
		t.Fatal("expired", n)
	}
	// Two attempts on one message must count both sets of tokens.
	usage := NewUsageModel(db)
	for i := 0; i < 2; i++ {
		must(usage.Record(ctx, UsageRecord{UserID: "100", MessageID: 5, PromptTokens: 2000, CompletionTokens: 1000, Model: "test", Status: "failed"}))
	}
	key, _ := QuotaDay(now)
	total, e := SpendToday(ctx, db, key)
	must(e)
	if total != 8000 {
		t.Fatal("retry cost", total)
	}
	p, e = ReadQuotaPolicy(ctx, db)
	must(e)
	p.BudgetCents = 1
	must(SaveQuotaPolicy(ctx, db, p, "123"))
	must(RecordSpend(ctx, db, "report", UsageRecord{UserID: "201", Model: "report", PromptTokens: 2000}))
	_, _, e = store.CreateSession(ctx, "101", "general", "auto", "v3", "事业如何", "", "", "")
	if !errors.Is(e, ErrBudgetPaused) {
		t.Fatal("budget", e)
	}
	_, e = store.CreateTurn(ctx, sessions[1], 57, "100", "继续", "", "", "")
	must(e)
	p, e = ReadQuotaPolicy(ctx, db)
	must(e)
	p.BudgetCents = 2
	must(SaveQuotaPolicy(ctx, db, p, "123"))
	s, id, e := store.CreateSession(ctx, "101", "general", "auto", "v3", "事业如何", "", "", "")
	must(e)
	ok, e := store.PrepareRetry(ctx, s.Id, id, 0, "101")
	must(e)
	if ok {
		t.Fatal("retry accepted for pending message")
	}
	exec("UPDATE ai_message SET status='failed' WHERE id=?", id)
	ok, e = store.PrepareRetry(ctx, s.Id, id, 0, "101")
	must(e)
	if !ok {
		t.Fatal("failed message did not retry")
	}
	b, e = ReadBalance(ctx, db, "101", 0, time.Now())
	must(e)
	if b.DailyRequests != 2 {
		t.Fatal(fmt.Sprintf("retry balance %+v", b))
	}
	t.Log("20 simultaneous requests with 1 left: 1 accepted; two independent 5-turn reports; membership cap 30; budget stop, gift, recovery and retry passed")
}
