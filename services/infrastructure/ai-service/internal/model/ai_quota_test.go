package model

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func expectPolicy(m sqlmock.Sqlmock) {
	m.ExpectQuery("SELECT revision,free_daily").WillReturnRows(sqlmock.NewRows(strings.Split(quotaColumns, ",")).AddRow(1, 5, 1, 5, 12, 12, 0, 80, true, 1.0, 2.0))
}
func expectBucket(m sqlmock.Sqlmock, user, kind string, n, limit int) {
	m.ExpectExec("INSERT INTO ai_usage_counter").WithArgs(user, kind, sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 0))
	m.ExpectQuery("SELECT request_count FROM ai_usage_counter.*FOR UPDATE").WithArgs(user, kind, sqlmock.AnyArg()).WillReturnRows(sqlmock.NewRows([]string{"request_count"}).AddRow(n))
	if n < limit {
		m.ExpectExec("UPDATE ai_usage_counter").WithArgs(user, kind, sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))
	}
}
func expectChatCharge(m sqlmock.Sqlmock, minute, day int) {
	expectPolicy(m)
	expectBucket(m, "42", "ask_minute", minute, 12)
	if minute >= 12 {
		return
	}
	expectBucket(m, "42", "ask_day", day, 5)
	if day >= 5 {
		m.ExpectExec("UPDATE ai_question_credit SET").WithArgs(int64(99), "42").WillReturnResult(sqlmock.NewResult(0, 0))
	}
}
func TestQuotaFlow(t *testing.T) {
	for _, tc := range []struct {
		name        string
		minute, day int
		want        error
	}{
		{"last", 11, 4, nil}, {"daily", 1, 5, ErrChatDay}, {"minute", 12, 0, ErrChatMinute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, m, _ := sqlmock.New()
			defer db.Close()
			expectChatCharge(m, tc.minute, tc.day)
			e := chargeChat(context.Background(), sqlx.NewSqlConnFromDB(db), "42", 0, 99, "我的工作怎么选", time.Now())
			if !errors.Is(e, tc.want) {
				t.Fatalf("%v", e)
			}
			if e = m.ExpectationsWereMet(); e != nil {
				t.Fatal(e)
			}
		})
	}
}
func TestReportGiftBeforeDaily(t *testing.T) {
	db, m, _ := sqlmock.New()
	defer db.Close()
	expectPolicy(m)
	expectBucket(m, "42", "ask_minute", 0, 12)
	expectBucket(m, "report:33", "report_gift", 4, 5)
	if e := chargeChat(context.Background(), sqlx.NewSqlConnFromDB(db), "42", 33, 99, "为什么", time.Now()); e != nil {
		t.Fatal(e)
	}
	if e := m.ExpectationsWereMet(); e != nil {
		t.Fatal(e)
	}
}
func TestScopeAndClock(t *testing.T) {
	for _, s := range []string{"帮我写一个 Python 脚本", "write a python function", "写一篇英语作文", "今天北京天气怎么样", "帮我做数学题"} {
		if !OffTopic(s) {
			t.Error(s)
		}
	}
	for _, s := range []string{"我的职业方向是写代码吗", "帮我写下八字的五行", "明天搬家合适吗", "我已确认补充资料", "怎么退款", "再具体一点"} {
		if OffTopic(s) {
			t.Error(s)
		}
	}
	day, start := QuotaDay(time.Date(2026, 12, 16, 16, 0, 0, 0, time.UTC))
	if day != 20261217 || start.Hour() != 0 {
		t.Fatal(day, start)
	}
	p := QuotaPolicy{BudgetCents: 500}
	if p.Paused(4999999) || !p.Paused(5000000) {
		t.Fatal("budget boundary")
	}
}
