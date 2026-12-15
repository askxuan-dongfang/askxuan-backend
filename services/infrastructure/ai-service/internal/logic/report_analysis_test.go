package logic

import (
	"context"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/svc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func TestAnalysisRejectsTablesAndRepeatedFiller(t *testing.T) {
	intro := "你们都在为旅行做准备，分歧主要出在何时决定行程，提前约定可改的时段能减少临时争执。\n\n若真正顾虑的是退票费，先问清哪些预订不可退，观察临时改行程是否还会引起争执。"
	chapter := "两个人可以各写下一件最期待的事，把这两个项目保护起来，其他时间留给当天安排。"
	table := "| 甲方 | 乙方 |\n|---|---|\n| 甲子 | 壬戌 |"
	for _, s := range []string{table, intro + "\n## 商量行程\n" + table, intro + "\n## 商量行程\n" + chapter + "\n## 临时改动\n" + chapter} {
		if validateAnalysis(s) == nil {
			t.Fatal("a table or duplicate paragraph passed as interpretation")
		}
	}
	if err := validateAnalysis(intro + "\n## 商量行程\n" + chapter + "\n" + table); err != nil {
		t.Fatal(err)
	}
	for _, topic := range []string{"bazi", "ziwei", "marriage", "qimen", "liuyao", "tarot", "fortune", "date_select", "face_palm", "dream", "naming", "fengshui"} {
		if analysisFocus[topic] == "" {
			t.Fatal(topic)
		}
	}
}

func TestComparisonIsScopedToOneQuestionAndItsRetry(t *testing.T) {
	report := &Report{ID: 9, Title: "主报告", InputsJSON: `{"birthDate":"1992-05-17"}`}
	messages := []*model.AIMessage{
		{Id: 1, Role: "user", Status: "completed", Content: "请对照", InputJSON: `{"_compareReport":"11"}`},
		{Id: 3, Role: "user", Status: "completed", Content: "只看自己的", InputJSON: "{}"},
	}
	for _, tc := range []struct{ id, other int64 }{{2, 11}, {4, 0}, {2, 11}} {
		in, e := liveContext(messages, tc.id, 3, report)
		if e != nil || in.Report.CompareID != tc.other || len(in.Facts) != 1 || in.Facts["birthDate"] != "1992-05-17" {
			t.Fatal(in, e)
		}
	}
	saved, e := withWebSearch(&svc.ServiceContext{}, `{"_compareReport":"12"}`, false)
	if e != nil || strings.Contains(saved, "compareReport") {
		t.Fatal("comparison id leaked via profile")
	}
}

func TestComparisonRequiresSeparateOwnedUnlockedReport(t *testing.T) {
	db, m, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := &svc.ServiceContext{DB: sqlx.NewSqlConnFromDB(db)}
	if _, e := comparisonReport(context.Background(), s, "owner", 1, 1); e == nil {
		t.Fatal("same report")
	}
	for _, paid := range []int64{0, 1} {
		m.ExpectQuery("SELECT .*FROM ai_report WHERE id=.* AND user_id=").WithArgs(int64(2), "owner").
			WillReturnRows(sqlmock.NewRows([]string{"id", "report_no", "status", "price_cents", "chapters_json", "content"}).AddRow(2, "R2", "ready", 100, "[]", "可见正文"))
		m.ExpectQuery("SELECT COUNT.*askxuan_payment.payment").WithArgs("R2", "owner", int64(100), int64(100)).WillReturnRows(sqlmock.NewRows([]string{"paid"}).AddRow(paid))
		r, e := comparisonReport(context.Background(), s, "owner", 1, 2)
		if paid == 0 && (e == nil || r != nil) || paid == 1 && (e != nil || r == nil || r.Content != "可见正文") {
			t.Fatal(paid, r, e)
		}
	}
	if e := m.ExpectationsWereMet(); e != nil {
		t.Fatal(e)
	}
}

func TestConventionUsesCorrectedClockAndActualSchool(t *testing.T) {
	in := map[string]any{"birthHour": float64(23)}
	if !strings.Contains(chartConvention("bazi", in, nil), "零点") {
		t.Fatal("missing late Zi notice")
	}
	chart := map[string]any{"时间校正": map[string]any{"实际排盘时间": "1992-05-17T22:24"}}
	if chartConvention("bazi", in, chart) != "" {
		t.Fatal("used clock instead of solar time")
	}
	in = map[string]any{"hour": float64(0), "zhiFuJiGong": "ji_liuyi"}
	chart = map[string]any{"时间校正": map[string]any{"实际排盘时间": "2025-12-31T23:52"}, "基本信息": map[string]any{"值符": "天禽星"}}
	note := chartConvention("qimen", in, chart)
	if !strings.Contains(note, "晚子时") || !strings.Contains(note, "寄艮八") {
		t.Fatal(note)
	}
}

func TestCaseAnalysisRollout(t *testing.T) {
	for _, tc := range []struct {
		enabled bool
		topics  string
		want    bool
	}{
		{true, "", false}, {true, "liuyao,dream", false}, {true, "fortune, bazi", true}, {true, "bazi_dayun", false}, {false, "*", false}, {true, "*", true},
	} {
		if useCaseAnalysis(tc.enabled, tc.topics, "bazi") != tc.want {
			t.Error(tc)
		}
	}
}
