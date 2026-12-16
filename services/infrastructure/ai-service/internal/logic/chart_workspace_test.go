package logic

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/askxuan/ai-service/internal/askagent"
	"github.com/askxuan/ai-service/internal/config"
	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/reportdoc"
	"github.com/askxuan/ai-service/internal/svc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func TestChartIdsScopedToCurrentMessage(t *testing.T) {
	rows := []*model.AIMessage{{Id: 1, Role: model.RoleUser, Status: model.MessageStatusCompleted, Content: "对照", InputJSON: `{"_chartIds":[42,51],"birthTime":"09:00"}`}, {Id: 3, Role: model.RoleUser, Status: model.MessageStatusCompleted, Content: "新问题", InputJSON: "{}"}}
	first, e := liveContext(rows, 2, 0, nil)
	if e != nil || len(first.ChartIDs) != 2 || first.ChartIDs[1] != 51 || first.Facts["_chartIds"] != nil {
		t.Fatal(first, e)
	}
	second, e := liveContext(rows, 4, 0, nil)
	if e != nil || len(second.ChartIDs) != 0 || second.Facts["birthTime"] != "09:00" {
		t.Fatal(second, e)
	}
}
func TestWorkspaceOwnedChatSnapshot(t *testing.T) {
	db, m, _ := sqlmock.New()
	defer db.Close()
	s := &svc.ServiceContext{DB: sqlx.NewSqlConnFromDB(db), AIConfig: config.AIConf{HarnessEnabled: true}}
	ctx := context.Background()
	for _, ids := range [][]int64{{-4}, {3, 3}, {2, 3, 4}} {
		if _, e := attachCharts(ctx, s, "a", "{}", ids); e == nil {
			t.Fatal(ids)
		}
	}
	m.ExpectQuery("SELECT id FROM ai_chart_snapshot").WithArgs("a", "chat:17").WillReturnRows(sqlmock.NewRows([]string{"id"}))
	m.ExpectQuery("SELECT CAST.*JOIN ai_session").WithArgs(int64(17), "a").WillReturnRows(sqlmock.NewRows([]string{"data"}).AddRow(`{"_agent":{"charts":[{"kind":"cards","title":"本次牌阵","source":"tarot","items":[{"label":"过去","value":"星币六"}]}]}}`))
	m.ExpectExec("INSERT INTO ai_chart_snapshot").WithArgs("a", "chat:17", "本次牌阵", "tarot", "chat", int64(17), sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(8, 1))
	m.ExpectQuery("SELECT id,title,skill_code").WithArgs("a", int64(8)).WillReturnRows(sqlmock.NewRows([]string{"id", "title", "skill_code", "origin", "source_id", "created_at", "payload"}).AddRow(8, "本次牌阵", "tarot", "chat", 17, "2026-12-16", `[{"kind":"cards","title":"本次牌阵","source":"tarot","items":[{"label":"过去","value":"星币六"}]}]`))
	c, e := ChartSave(ctx, s, "a", ChartRequest{MessageID: 17})
	if e != nil || c.ID != 8 || c.Blocks[0].Items[0].Value != "星币六" {
		t.Fatal(c, e)
	}
	m.ExpectQuery("SELECT id,title,skill_code").WithArgs("b", int64(8)).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	if _, e := attachCharts(ctx, s, "b", "{}", []int64{8}); e == nil {
		t.Fatal("unowned chart")
	}
	if e := m.ExpectationsWereMet(); e != nil {
		t.Fatal(e)
	}
}
func TestChartDetailDoesNotVoteOnDifferentCharts(t *testing.T) {
	type M = map[string]any
	for _, v := range []struct {
		tool          string
		chart, detail M
	}{
		{"bazi_wuxing", M{"基本信息": M{"日主": "甲"}}, M{"日主": M{"天干": "乙"}}},
		{"ziwei_palace", M{"十二宫位": []any{M{"宫位索引": 2, "干支": "乙丑", "宫位": "官禄"}}}, M{"宫位概览": M{"宫位索引": 3, "干支": "乙丑", "宫位": "官禄"}}},
		{"bazi_hepan", M{"四柱": []any{M{"柱": "日柱", "干支": "壬申"}}}, M{"双方": []any{M{"四柱": []any{M{"柱": "日柱", "干支": "丙戌"}}}, M{}}}},
	} {
		if verifyChartDetail(v.tool, []computedChart{{data: v.chart}}, v.detail) == nil {
			t.Fatal(v.tool)
		}
	}
}
func TestLiteratureCarriesNumberedEvidence(t *testing.T) {
	in := askagent.Input{KnowledgeEnabled: true, References: func(_ context.Context, name, q string) (string, error) {
		if name != "search_knowledge" || !strings.Contains(q, "風山漸") {
			t.Fatal(q)
		}
		return `{"hits":[{"id":"abc","citation":1,"title":"周易","text":"原典文字"}]}`, nil
	}}
	b := reportdoc.Block{Source: "liuyao", Title: "本卦与变卦", Items: []reportdoc.Item{{Label: "原卦", Value: "風山漸"}}}
	preloadLiterature(context.Background(), &in, literatureQuery("liuyao", []reportdoc.Block{b}))
	if len(in.Messages) != 1 || !strings.Contains(in.Messages[0].Content, "原典文字") {
		t.Fatal("source missing")
	}
	d := reportdoc.New()
	for _, id := range []int{1, 2} {
		raw, _ := json.Marshal(map[string]any{"hits": []any{map[string]any{"citation": 1, "text": "原文"}, map[string]any{"citation": id, "text": "原文"}}})
		d.Add("search_knowledge", string(raw))
	}
	uniqueReferences(&d)
	if len(d.Blocks) != 2 || len(d.Blocks[0].Items) != 1 || len(d.Blocks[1].Items) != 1 || d.Blocks[1].Items[0].Label != "资料2" {
		t.Fatal(d.Blocks)
	}
}
