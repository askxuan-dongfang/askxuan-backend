//go:build calculation_acceptance

package logic

import (
	"context"
	"encoding/json"
	"github.com/askxuan/ai-service/internal/askagent"
	"github.com/askxuan/ai-service/internal/knowledge"
	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/provider"
	"github.com/askxuan/ai-service/internal/svc"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"os"
	"strings"
	"testing"
	"time"
)

// Only synthetic subjects are written, with scoped teardown. No customer
// account, paid entitlement, order or business chat is created by this suite.
func testWorkspaceLive(t *testing.T, s *svc.ServiceContext) {
	ctx := context.Background()
	owner := "qa-" + uuid.NewString()
	if !s.MemoryEnabled || !s.KnowledgeEnabled || s.Knowledge == nil || !s.AIConfig.HarnessEnabled {
		t.Fatal("profile unavailable")
	}
	s.UsageModel = model.NewUsageModel(s.DB)
	defer func() {
		for _, query := range []string{"DELETE FROM ai_chart_snapshot WHERE user_id=?", "DELETE FROM ai_usage_counter WHERE user_id=?", "DELETE FROM ai_reference_entry WHERE kind='memory' AND owner=?", "DELETE FROM ai_reference_scope WHERE scope_key=CONCAT('memory:',?)"} {
			if _, e := s.DB.ExecCtx(ctx, query, owner); e != nil {
				t.Errorf("synthetic clean-up %T", e)
			}
		}
	}()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatalf("acceptance failed %T %.140s", e, e.Error())
		}
	}
	raw, e := os.ReadFile("/fixtures.json")
	must(e)
	var forms map[string]map[string]any
	must(json.Unmarshal(raw, &forms))
	if os.Getenv("WX_PLATES_ONLY") == "yes" {
		for _, code := range []string{"xiaoliuren", "daliuren", "meihua", "tarot", "liuyao"} {
			req := ChartRequest{Skill: code, RequestKey: uuid.NewString(), Inputs: forms[code]}
			if code == "liuyao" {
				req.Tosses = []int{3, 0, 1, 3, 1, 1}
				req.Inputs = map[string]any{"timeBasis": "beijing", "yongShenTarget": "all"}
			}
			chart, e := ChartSave(ctx, s, owner, req)
			must(e)
			same, e := ChartSave(ctx, s, owner, req)
			must(e)
			first, _ := json.Marshal(chart.Blocks)
			repeat, _ := json.Marshal(same.Blocks)
			if chart.ID != same.ID || string(first) != string(repeat) || len(chart.Blocks) == 0 {
				t.Fatal("changed saved plate", code)
			}
			if _, e := ChartGet(ctx, s, owner+"-private", chart.ID); e == nil {
				t.Fatal("foreign chart access")
			}
			switch code {
			case "liuyao":
				if !strings.Contains(string(first), "风山渐") || !strings.Contains(string(first), "巽为风") || !strings.Contains(string(first), "六次投币") {
					t.Fatal("cast did not match supplied coins")
				}
			case "xiaoliuren":
				if !strings.Contains(string(first), "诗诀") {
					t.Fatal("no result detail")
				}
			case "daliuren":
				if !strings.Contains(string(first), "三传") || !strings.Contains(string(first), "月将") {
					t.Fatal("no transmission or general")
				}
			case "meihua":
				if !strings.Contains(string(first), "体用关系") {
					t.Fatal("missing trigrams")
				}
			}
			if dir := os.Getenv("WX_SYNTHETIC_OUT"); dir != "" {
				must(os.WriteFile(dir+"/"+code+".json", first, 0600))
			}
			must(ChartRemove(ctx, s, owner, chart.ID))
			t.Logf("PLATE %s blocks=%d stable=true isolated=true", code, len(chart.Blocks))
		}
		return
	}
	var pair []int64
	if os.Getenv("WX_MEMORY_ONLY") != "yes" {
		for i, code := range []string{"bazi", "ziwei", "qimen", "liuyao", "tarot", "meihua", "daliuren", "xiaoliuren", "taiyi", "astrology", "almanac", "naming", "fengshui", "date_select", "fortune"} {
			if n := s.AIConfig.MinuteRequestLimit; n > 0 && i > 0 && i%n == 0 {
				time.Sleep(time.Until(time.Now().Truncate(time.Minute).Add(time.Minute)) + time.Second)
			}
			req := ChartRequest{Skill: code, Title: "合成 · " + code, Inputs: forms[code], RequestKey: uuid.NewString()}
			row, e := ChartSave(ctx, s, owner, req)
			if e != nil {
				t.Errorf("CHART %s error %T %.118s", code, e, e.Error())
				continue
			}
			if row.ID <= 0 || len(row.Blocks) == 0 {
				t.Errorf("CHART %s missing blocks", code)
				continue
			}
			again, e := ChartSave(ctx, s, owner, req)
			must(e)
			a, _ := json.Marshal(row.Blocks)
			b, _ := json.Marshal(again.Blocks)
			if row.ID != again.ID || string(a) != string(b) {
				t.Fatal("changed original chart")
			}
			if _, e := ChartGet(ctx, s, owner+"-other", row.ID); e == nil {
				t.Fatal("other owner read")
			}
			if e := ChartRemove(ctx, s, owner+"-other", row.ID); e == nil {
				t.Fatal("other owner remove")
			}
			if code == "tarot" || code == "liuyao" {
				pair = append(pair, row.ID)
			}
			t.Logf("CHART %s blocks=%d original=stable otherOwner=denied", code, len(row.Blocks))
		}
		rows, e := ChartList(ctx, s, owner, 0)
		must(e)
		t.Logf("WORKSPACE count=%d", len(rows))
		if len(pair) != 2 {
			t.Fatal("no pair")
		}
	}
	entries := []knowledge.Entry{
		{Owner: owner, Title: "出行复盘", Text: "两人同意把周六上午保留为不排活动的半天，记号是青竹七号。", Kind: "memory", Source: "本人确认", Locator: "report:81", Enabled: true},
		{Owner: owner, Title: "出行复盘", Text: "不共享的候选是周一下午，记号是红桥九号。", Kind: "memory", Source: "本人确认", Locator: "report:82", Enabled: true},
		{Owner: owner, Title: "出行复盘", Text: "不启用的记忆。", Kind: "memory", Source: "本人确认", Locator: "report:81", Enabled: false},
	}
	for i, entry := range entries {
		entries[i], e = s.Knowledge.Save(ctx, entry)
		must(e)
	}
	hits, e := s.Knowledge.Search(ctx, "memory", owner, "出行复盘")
	must(e)
	if len(hits.Hits) > 0 {
		t.Fatal("report-only memory outside its scope")
	}
	other, e := s.Knowledge.ReportMemories(ctx, owner+"-other", "出行复盘", 81)
	must(e)
	if len(other.Hits) > 0 {
		t.Fatal("memory owner mismatch")
	}
	selected, e := selectReportModel(ctx, s, "marriage")
	must(e)
	req := provider.Request{Model: selected, SessionID: owner, MaxTokens: 2400}
	chat, e := provider.NewEinoModel(ctx, s.Provider, req)
	must(e)
	var calls []string
	h := askagent.Hooks{Call: func(ctx context.Context, server, name, args string, fn func() (string, error)) (string, error) {
		calls = append(calls, name)
		return fn()
	}}
	a := askagent.Input{Report: &askagent.Report{ID: 81, Title: "合成旅行报告", Content: "双方出发前各保留一件最想做的事情。报告当时未定具体留白时段。"}, Question: "这份旅行报告当初怎么建议的？我后来确认的半天和记号是什么？请各用一句话复述。", ContextWindow: 64000, OutputTokens: 2400, Timeout: 100 * time.Second}
	a.Messages = []*schema.Message{schema.UserMessage(a.Question)}
	bindReferences(s, &a, owner, nil)
	count, e := prepareFollowup(ctx, s, owner, &a, h)
	must(e)
	if count != 1 {
		t.Fatalf("memory count %d", count)
	}
	out, e := askagent.Execute(ctx, chat, a, nil, s.Guard, h)
	must(e)
	if !strings.Contains(out.Text, "青竹七号") || strings.Contains(out.Text, "红桥九号") || !strings.Contains(strings.Join(calls, ","), "read_report") {
		t.Fatalf("not grounded %.170s tools=%v", out.Text, calls)
	}
	t.Logf("MEMORY count=%d owned=true privateExcluded=true calls=%v answer=%.190s", count, calls, out.Text)
	must(s.Knowledge.Delete(ctx, "memory", owner, entries[0].ID))
	hits, e = s.Knowledge.ReportMemories(ctx, owner, "出行复盘", 81)
	must(e)
	if len(hits.Hits) != 0 {
		t.Fatal("recalled deleted memory")
	}
	t.Log("MEMORY deleted=excluded")
	if len(pair) == 0 {
		return
	}
	input, e := attachCharts(ctx, s, owner, "{}", pair)
	must(e)
	messages := []*model.AIMessage{{Id: 1, Role: model.RoleUser, Status: model.MessageStatusCompleted, Content: "只说两张原盘中实际得到的本卦名称与塔罗牌名。无需重新起卦、抽牌或解读，不要解释。", InputJSON: input}}
	follow, e := liveContext(messages, 2, 5, nil)
	must(e)
	_, e = prepareFollowup(ctx, s, owner, &follow, h)
	must(e)
	follow.ContextWindow = 64000
	follow.OutputTokens = 2400
	follow.Timeout = 100 * time.Second
	out, e = askagent.Execute(ctx, chat, follow, nil, s.Guard, h)
	must(e)
	for _, id := range pair {
		item, e := ChartGet(ctx, s, owner, id)
		must(e)
		for _, b := range item.Blocks {
			if b.Kind == "cards" || b.Title == "本卦与变卦" {
				if !strings.Contains(out.Text, b.Items[0].Value) {
					t.Errorf("answer missed %s", b.Title)
				}
			}
		}
	}
	if out.ToolCalls != 0 {
		t.Errorf("unexpected redraw %d", out.ToolCalls)
	}
	t.Logf("PAIR count=%d redraw=%d answer=%.145s", len(pair), out.ToolCalls, out.Text)
	must(ChartRemove(ctx, s, owner, pair[0]))
	if _, e := prepareFollowup(ctx, s, owner, &follow, h); e == nil {
		t.Fatal("deleted chart reused")
	}
	t.Log("PAIR deleted=excluded")
}
