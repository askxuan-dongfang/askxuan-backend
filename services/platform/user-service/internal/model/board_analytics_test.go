package model

import (
	"context"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func TestBoardActivityCounts(t *testing.T) {
	start := time.Date(2026, 11, 27, 0, 0, 0, 0, boardTime)
	at := func(day, second int) string {
		return start.AddDate(0, 0, day).Add(time.Duration(second) * time.Second).Format(boardDateTime)
	}
	events := []reportEvent{
		{Actor: "u:7", Client: "h5", Board: "ai", Action: "click", Placement: "home", Time: at(0, 1)},
		{Actor: "u:7", Client: "h5", Board: "ai", Action: "show", Placement: "home", Time: at(0, 1)},
		{Actor: "u:7", Client: "ios", Board: "ai", Action: "show", Placement: "navigation", Time: at(0, 2)},
		{Actor: "u:7", Client: "ios", Board: "ai", Action: "visit", Time: at(0, 2), DurationMS: 2000},
		{Actor: "u:7", Client: "h5", Board: "ai", Action: "visit", Time: at(0, 3), DurationMS: 4000},
		{Actor: "u:7", Client: "ios", Board: "shop", Action: "visit", Time: at(0, 4)},
		{Actor: "g:h5:guest", Client: "h5", Board: "ai", Action: "visit", Time: at(0, 5)},
		{Actor: "u:8", Client: "ios", Board: "ai", Action: "click", Placement: "home", Time: at(0, 6)},
		{Actor: "u:7", Client: "h5", Board: "ai", Action: "visit", Time: at(1, 1)},
	}
	business := []reportEvent{
		{Actor: "u:7", Board: "ai", Action: "ask", Time: at(0, 2), DurationMS: 1300},
		{Actor: "u:7", Board: "ai", Action: "paid", Time: at(0, 7)},
		{Actor: "u:8", Board: "ai", Action: "ask", Time: at(0, 7), DurationMS: 1700},
		{Actor: "u:7", Board: "points", Action: "participate", Time: at(0, 8), Campaign: 1},
		{Actor: "u:7", Board: "points", Action: "participate", Time: at(0, 9), Campaign: 1},
		{Actor: "u:7", Board: "points", Action: "participate", Time: at(1, 1), Campaign: 2},
		{Actor: "u:8", Board: "points", Action: "participate", Time: at(1, 2), Campaign: 1},
	}
	var report BoardReport
	summarizeBoardEvents(&report, events, business, start, 2, "")
	if got := report.Trend[0]; got.Users != 1 || got.Visitors != 1 {
		t.Fatalf("cross-board and cross-client daily users: %+v", got)
	}
	ai := report.Boards[3]
	wantUsage := BoardUsage{Users: 1, Visitors: 1, MultiDay: 1}
	if report.Usage != wantUsage || ai.Usage != wantUsage || ai.Visits != 4 || ai.DwellSamples != 2 {
		t.Fatalf("usage must deduplicate people across clients and count active dates separately: platform=%+v ai=%+v", report.Usage, ai)
	}
	if ai.Entry != (BoardRate{Total: 1, Matched: 1}) || ai.Placements[2].Matched != 0 ||
		ai.KeyUsers != 2 || ai.Funnel[0].Users != 2 || ai.Funnel[1].Users != 1 ||
		ai.Funnel[2].Users != 1 || *ai.DwellMS != 3000 || *ai.AILatencyMS != 1500 {
		t.Fatalf("AI entries, dwell and ordered conversion: %+v", ai)
	}
	if got := *report.Boards[4].CampaignRepeat; got != (BoardRate{Total: 2, Matched: 1}) {
		t.Fatalf("repeat draws within the same campaign should count once: %+v", got)
	}

	report = BoardReport{}
	summarizeBoardEvents(&report, events, business, start, 2, "ios")
	if got := report.Boards[3].KeyUsers; got != 1 {
		t.Fatalf("unattributed business events appeared in a client report: %d", got)
	}
}

func TestBoardEventBoundary(t *testing.T) {
	now := time.Now()
	event := BoardEvent{ID: uuid.NewString(), Board: "shop", Action: "visit", At: now.UnixMilli(), DurationMS: 1200}
	batch := BoardEventBatch{Client: "h5", Visitor: uuid.NewString(), Events: []BoardEvent{event}}
	if !batch.Valid(0, now) {
		t.Fatal("a valid guest visit was rejected")
	}
	batch.Visitor = ""
	if batch.Valid(0, now) || !batch.Valid(42, now) {
		t.Fatal("a guest needs a visitor ID and an authenticated customer does not")
	}
	batch.Events[0].Action = "paid"
	if batch.Valid(42, now) {
		t.Fatal("a client cannot register a payment")
	}
}

func TestBoardAnalyticsMySQL(t *testing.T) {
	dsn := os.Getenv("BOARD_ANALYTICS_TEST_DSN")
	if dsn == "" {
		t.Skip("set BOARD_ANALYTICS_TEST_DSN for a fresh MySQL fixture with the board analytics migration")
	}
	ctx := context.Background()
	db := sqlx.NewMysql(dsn)
	now := time.Date(2025, 12, 1, 10, 0, 0, 0, boardTime)
	const owner = 9_812_750_001
	adminDSN := os.Getenv("BOARD_ANALYTICS_TEST_ADMIN_DSN")
	if adminDSN == "" {
		t.Fatal("set BOARD_ANALYTICS_TEST_ADMIN_DSN for the isolated fixture")
	}
	admin := sqlx.NewMysql(adminDSN)
	t.Cleanup(func() {
		for _, statement := range []string{
			"DELETE FROM askxuan_user.board_activity WHERE actor='u:9812750001'",
			"DELETE FROM askxuan_payment.refund WHERE refund_no='BOARD-REFUND'",
			"DELETE FROM askxuan_payment.payment_log WHERE payment_id BETWEEN 9812750001 AND 9812750005",
			"DELETE FROM askxuan_payment.wallet_ledger WHERE event_key='pay:BOARD-P1'",
			"DELETE FROM askxuan_payment.payment WHERE id BETWEEN 9812750001 AND 9812750005",
		} {
			if _, err := admin.ExecCtx(ctx, statement); err != nil {
				t.Error(err)
			}
		}
	})
	for _, statement := range []string{
		`INSERT INTO askxuan_payment.payment(id,payment_no,user_id,order_type,order_no,amount,channel,status) VALUES
		(9812750001,'BOARD-P1','9812750001','diy_order','BOARD-O1',20,'balance','success'),
		(9812750002,'BOARD-P2','9812750002','diy_order','BOARD-O3',25,'wechat','success'),
		(9812750003,'BOARD-P3','9812750001','diy_order','BOARD-O2',30,'alipay','success'),
		(9812750004,'BOARD-P4','9812750002','diy_order','BOARD-O3',25,'alipay','success'),
		(9812750005,'BOARD-P5','9812750002','diy_order','BOARD-O4',25,'alipay','success')`,
		`INSERT INTO askxuan_payment.wallet_ledger(user_id,event_key,kind,reference_no,available_delta,available_after,held_after,created_at)
		VALUES ('9812750001','pay:BOARD-P1','payment','BOARD-P1',-2000,100,0,'2025-10-27 10:00:00')`,
		`INSERT INTO askxuan_payment.payment_log(payment_id,action,response,create_time) VALUES
		(9812750002,'callback','success','2025-10-27 10:01:00'),
		(9812750003,'callback','success','2025-11-05 10:00:00'),
		(9812750004,'callback','success','2025-10-27 10:00:00'),
		(9812750005,'callback','success','2025-11-05 10:00:00')`,
		`INSERT INTO askxuan_payment.refund(refund_no,payment_id,amount,status)
		VALUES ('BOARD-REFUND',9812750005,25,'success')`,
	} {
		if _, err := admin.ExecCtx(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	write := func(client string, day int, duration int) BoardEvent {
		t.Helper()
		event := BoardEvent{ID: uuid.NewString(), Board: "diy", Action: "visit", At: now.AddDate(0, 0, day).UnixMilli(), DurationMS: duration}
		err := WriteBoardEvents(ctx, db, BoardEventBatch{Client: client, Events: []BoardEvent{event}}, owner)
		if err != nil {
			t.Fatal(err)
		}
		return event
	}
	write("h5", -9, 1000)
	write("ios", -8, 1000)
	this := write("h5", 0, 3000)
	write("ios", 0, 5000)
	this.DurationMS = 9000
	batch := BoardEventBatch{Client: "h5", Events: []BoardEvent{this}}
	if err := WriteBoardEvents(ctx, db, batch, owner); err != nil {
		t.Fatal(err)
	}
	this.DurationMS = 4000
	batch.Events[0] = this
	if err := WriteBoardEvents(ctx, db, batch, owner); err != nil {
		t.Fatal(err)
	}

	report, err := ReadBoardReport(ctx, db, 7, "", now)
	if err != nil {
		t.Fatal(err)
	}
	diy := report.Boards[1]
	if report.Trend[6].Users != 1 || diy.Revisit != (BoardRate{Total: 1, Matched: 1}) ||
		diy.DwellMS == nil || *diy.DwellMS != 7000 {
		t.Fatalf("expected cross-client deduplication, repeat visit and monotonic durations: %+v", diy)
	}
	if diy.Repurchase == nil || *diy.Repurchase != (BoardRate{Total: 2, Matched: 1}) {
		t.Fatalf("repurchase must deduplicate business orders and exclude fully refunded payments: %+v", diy.Repurchase)
	}
	h5, err := ReadBoardReport(ctx, db, 7, "h5", now)
	if err != nil || h5.Boards[1].Revisit != (BoardRate{Total: 1, Matched: 0}) {
		t.Fatalf("client-filtered revisit: %+v %v", h5, err)
	}
	paid := BoardBusinessStat{Board: "diy", Action: "paid", Users: 2, Records: 3}
	for _, history := range []BoardBusiness{report.Business, h5.Business} {
		if history.From != "2025-09-03" || history.To != "2025-12-01" || !slices.Contains(history.Rows, paid) {
			t.Fatalf("90-day business counts must include qualifying historical payments across clients: %+v", history)
		}
	}
	emptyStart := time.Date(2000, 1, 1, 0, 0, 0, 0, boardTime)
	emptyHistory, err := readBoardBusiness(ctx, db, emptyStart, emptyStart.AddDate(0, 0, 90))
	if err != nil || emptyHistory.Rows == nil || len(emptyHistory.Rows) != 0 {
		t.Fatalf("an empty history must return an empty list: %+v %v", emptyHistory, err)
	}
	personal, err := ReadUserBoardActivity(ctx, db, owner, now)
	if err != nil || len(personal) != 1 || personal[0].Days != 3 || personal[0].LastUsed != "2025-12-01 10:00" {
		t.Fatalf("user-specific usage: %+v %v", personal, err)
	}
}
