package logic

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestToolSummaryUsesOnlyVisibleRetrievalFields(t *testing.T) {
	for _, tt := range []struct{ name, raw, want string }{
		{"search_knowledge", `{"hits":[{"citation":1,"id":"secret","text":"春分原文","title":"节气"}],"graph":[{"value":"secret"}]}`, "节气 · 春分原文"},
		{"search_web", `{"sources":[{"title":"日历","snippet":"节气日期","url":"https://example.org/?q=secret"}]}`, "日历 · 节气日期"},
		{"read_webpage", `{"text":"页面摘要","url":"secret"}`, "页面摘要"},
		{"search_web", `{"sources":[{"url":"secret`, ""},
		{"recall_memory", "secret", "已检索当前用户明确保存的记忆"},
		{"read_report", "secret", "已读取本会话关联的已解锁报告"},
		{"lookup_platform_catalog", `{"count":0,"status":"ready"}`, `{"count":0,"status":"ready"}`},
	} {
		if got := toolSummary(tt.name, tt.raw); got != tt.want {
			t.Errorf("%s: %q", tt.name, got)
		}
	}
	args := traceInput("read_webpage", `{"url":"https://example.org/link?token=secret"}`)
	if len(args) != 1 || args["domain"] != "example.org" {
		t.Fatalf("unexpected arguments: %v", args)
	}
	if len(traceInput("read_report", `{"id":"secret"}`)) != 0 {
		t.Fatal("report id exposed")
	}
}

func TestToolSummaryCalculations(t *testing.T) {
	raw, err := os.ReadFile("../reportdoc/testdata/synthetic.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures map[string]json.RawMessage
	if err = json.Unmarshal(raw, &fixtures); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"bazi": "四柱命盘", "bazi_dayun": "大运时间轴", "almanac": "黄历"} {
		got := toolSummary(name, string(fixtures[name]))
		if !strings.Contains(got, want) || utf8.RuneCountInString(got) > 4000 || !utf8.ValidString(got) {
			t.Errorf("unexpected snapshot %s: %.70s", name, got)
		}
	}
	got := toolSummary("bazi", `{"四柱":[{"柱":"年柱","干支":"甲子"}],"placeResolutionInfo":{"resolved":true,"representative":true,"formattedAddress":"secret"},"时间校正":{"经度":"secret"}}`)
	if strings.Contains(got, "secret") || !strings.Contains(got, "甲子") {
		t.Errorf("unexpected summary %q", got)
	}
}
