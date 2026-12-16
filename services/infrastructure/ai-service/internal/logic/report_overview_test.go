package logic

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/askxuan/ai-service/internal/agent"
	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/provider"
	"github.com/askxuan/ai-service/internal/reportdoc"
)

func TestPersonalQuestionSkipsOnlyImplicitPrompts(t *testing.T) {
	for _, prompt := range []string{"", " \n　", "请围绕紫微斗数生成一份完整专题报告，梳理主要依据与可行建议。", "请根据已确认资料生成紫微斗数专题报告，区分计算依据与文化解释，给出行动建议。"} {
		if got := personalQuestion("紫微斗数", prompt); got != "" {
			t.Errorf("unexpected concern %q", got)
		}
	}
	for _, prompt := range []string{"请围绕事业生成一份完整专题报告，梳理主要依据与可行建议。", "请围绕紫微斗数生成一份完整专题报告，梳理主要依据与可行建议。重点想看夫妻宫。", "今年适合换工作吗？"} {
		if personalQuestion("紫微斗数", " "+prompt+" ") != prompt {
			t.Fatal("lost personal question", prompt)
		}
	}
}

func TestOverviewCoverageAndReview(t *testing.T) {
	rows := func(n int) [][]string {
		var out [][]string
		for i := 1; i <= n; i++ {
			out = append(out, []string{fmt.Sprintf("2026-12-%02d", i)})
		}
		return out
	}
	for _, tc := range []struct {
		code  string
		count int
		b     reportdoc.Block
	}{
		{"bazi", 6, reportdoc.Block{}}, {"ziwei", 12, reportdoc.Block{}}, {"marriage", 5, reportdoc.Block{}},
		{"qimen", 9, reportdoc.Block{}}, {"liuyao", 6, reportdoc.Block{}},
		{"fengshui", 3, reportdoc.Block{}}, {"fengshui", 5, reportdoc.Block{Kind: "ninepalaces", Items: []reportdoc.Item{{Label: "巽 · 东南"}, {Label: "中宫"}}}},
		{"date_select", 1, reportdoc.Block{Title: "日期逐日对照", Rows: rows(1)}},
		{"date_select", 14, reportdoc.Block{Title: "日期逐日对照", Rows: rows(14)}},
		{"naming", 3, reportdoc.Block{Title: "名字读音与用字核验", Rows: rows(3)}},
		{"tarot", 1, reportdoc.Block{Kind: "cards", Items: make([]reportdoc.Item, 1)}},
		{"tarot", 10, reportdoc.Block{Kind: "cards", Items: make([]reportdoc.Item, 10)}},
		{"dream", 4, reportdoc.Block{}}, {"fortune", 4, reportdoc.Block{}}, {"face_palm", 3, reportdoc.Block{}},
	} {
		t.Run(tc.code, func(t *testing.T) {
			tc.b.Source = tc.code
			plan := planOverview(tc.code, []reportdoc.Block{tc.b})
			if len(plan.sections) != tc.count || plan.focus == "" {
				t.Fatalf("bad plan: %+v", plan)
			}
			writer := reportInstruction(&Report{SkillCode: tc.code}, &model.AISkill{PromptTemplate: plan.instructions()})
			if strings.Contains(writer, "3至5条") || !strings.Contains(writer, plan.focus) {
				t.Fatal("writer narrowed the reading")
			}
			req, e := reportCalibrationRequest(provider.Request{MaxTokens: 1024}, 32768, reportCalibrationInput{Topic: tc.code, OverviewFocus: plan.focus})
			if e != nil || !strings.Contains(req.SystemPrompt, plan.focus) || strings.Contains(req.SystemPrompt, "回答问题。若全文") {
				t.Fatal(e)
			}
			var sections []string
			for _, label := range plan.sections {
				sections = append(sections, "### "+label+"\n这里结合本次资料解释相邻信息如何影响理解，区分适用条件并说明可以自己核实的变化。"+label)
			}
			content := strings.Join(sections, "\n")
			if err := plan.validate(strings.ReplaceAll(content, "### 命宫\n", "### 命宫 · 破军坐守\n")); err != nil {
				t.Fatal(err)
			}
			if err := plan.validate(content); err != nil {
				t.Fatal(err)
			}
			if err := plan.validate(strings.Join(sections[:len(sections)-1], "\n")); err == nil || !strings.Contains(err.Error(), plan.sections[len(sections)-1]) {
				t.Fatalf("missing section undetected: %v", err)
			}
			if plan.validate("### "+plan.sections[0]+"\n|"+strings.Repeat("列出数字", 30)+"|") == nil {
				t.Fatal("table accepted as interpretation")
			}
		})
	}
	plan := planOverview("ziwei", nil)
	var parts []string
	for _, label := range plan.sections {
		parts = append(parts, "### "+label+"\n"+strings.Repeat("复制一段同样的话", 6))
	}
	if plan.validate(strings.Join(parts, "\n")) == nil {
		t.Fatal("same paragraph recycled for twelve palaces")
	}
}

func TestOverviewLiuyaoUsesAllOrExplicitTargets(t *testing.T) {
	for _, tc := range []struct {
		raw string
		n   int
	}{
		{`{"method":"number","numbers":"5 7 2"}`, 5},
		{`{"method":"number","numbers":"5 7 2","yongShenTarget":"all"}`, 5},
		{`{"method":"number","numbers":"5 7 2","yongShenTarget":"兄弟"}`, 1},
	} {
		raw, e := agent.BuildToolArguments("liuyao", agent.OverviewTask, tc.raw, time.Now())
		var args struct {
			Question        string
			YongShenTargets []string
		}
		if e != nil || json.Unmarshal([]byte(raw), &args) != nil || args.Question == "" || len(args.YongShenTargets) != tc.n || (tc.n == 1 && args.YongShenTargets[0] != "兄弟") {
			t.Fatal(raw, e)
		}
	}
}
