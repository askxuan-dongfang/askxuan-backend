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
	for _, table := range []string{"ai_quota_policy", "ai_quota_member", "ai_question_credit", "ai_quota_spend", "ai_usage_counter", "ai_usage_log", "ai_session", "ai_message"} {
		exec("DROP TABLE IF EXISTS " + table)
		defer raw.Exec("DROP TABLE IF EXISTS " + table)
		if strings.HasPrefix(table, "ai_quota_") || table == "ai_question_credit" {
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
	increment, err := os.ReadFile("../../../../../scripts/db/20261216_ai_question_credits.sql")
	must(err)
	for i := 0; i < 2; i++ {
		exec(strings.ReplaceAll(strings.ReplaceAll(string(increment), "askxuan_ai.", ""), "table_schema='askxuan_ai'", "table_schema=DATABASE()"))
	}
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
	if p.PointPrice != 1 {
		t.Fatal("initial points price", p.PointPrice)
	}
	exec("INSERT INTO ai_question_credit(user_id,request_key,reference_no,points) VALUES('100',UUID(),'test-1',1),('other',UUID(),'test-2',1)")
	credits := func(id string, want int64) {
		t.Helper()
		n, err := PointCredits(ctx, db, id)
		must(err)
		if n != want {
			t.Fatalf("credits %s=%d, want %d", id, n, want)
		}
	}
	if _, e = store.CreateTurn(ctx, sessions[0], 0, "100", "帮我写个Python脚本", "", "", ""); !errors.Is(e, ErrOffTopic) {
		t.Fatal(e)
	}
	credits("100", 1)
	if n := count(55, 20); n != 1 {
		t.Fatal("one redeemed opportunity", n)
	}
	credits("100", 0)
	credits("other", 1)
	var reserved int64
	must(raw.QueryRow("SELECT message_id FROM ai_question_credit WHERE user_id='100'").Scan(&reserved))
	must(store.FailMessage(ctx, reserved, "模拟中止"))
	must(store.FailMessage(ctx, reserved, "重放中止"))
	credits("100", 1)
	consumed, e := store.CreateTurn(ctx, sessions[0], 0, "100", "再问一次", "", "", "")
	must(e)
	credits("100", 0)
	must(store.RecoverPending(ctx))
	credits("100", 1)
	accepted, e := store.PrepareRetry(ctx, sessions[0], consumed, 0, "100")
	must(e)
	if !accepted {
		t.Fatal("retry not accepted")
	}
	credits("100", 0)
	must(store.CompleteMessage(ctx, consumed, CompletionMeta{Content: "合成答案", InputJSON: "{}"}))
	must(store.FailMessage(ctx, consumed, "迟到的取消"))
	credits("100", 0)
	if n := count(0, 1); n != 0 {
		t.Fatal("already redeemed")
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
	exec("INSERT INTO ai_question_credit(user_id,request_key,reference_no,points) VALUES('100',UUID(),'test-3',1)")
	_, e = store.CreateTurn(ctx, sessions[1], 57, "100", "继续", "", "", "")
	must(e)
	p, e = ReadQuotaPolicy(ctx, db)
	must(e)
	credits("100", 1)
	_, e = store.CreateTurn(ctx, sessions[2], 0, "100", "继续", "", "", "")
	must(e)
	credits("100", 0)
	p.BudgetCents = 2
	must(SaveQuotaPolicy(ctx, db, p, "123"))
	exec("INSERT INTO ai_question_credit(user_id,request_key,reference_no,points) VALUES('101',UUID(),'test-4',1)")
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
	credits("101", 1)
	if b.DailyRequests != 2 {
		t.Fatal(fmt.Sprintf("retry balance %+v", b))
	}
	t.Log("20 simultaneous requests with 1 left: 1 accepted; two independent 5-turn reports; single credit contention, failure, restart and retry; budget stop, gift, recovery and retry passed")
}
