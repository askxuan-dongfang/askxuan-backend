package logic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/askxuan/ai-service/internal/agent"
	"github.com/askxuan/ai-service/internal/reportdoc"
	"github.com/askxuan/ai-service/internal/svc"
)

func TestCalculationDetailsReuseConfirmedFacts(t *testing.T) {
	type facts = map[string]any
	for _, tc := range []struct {
		code     string
		in       facts
		charts   []computedChart
		expected []string
	}{
		{"ziwei", facts{"focusPalace": "夫妻"}, []computedChart{{"ziwei", facts{"birthYear": 1992.0}, nil}}, []string{"ziwei_palace"}},
		{"bazi", facts{"targetDate": "2026-12-15"}, []computedChart{{"bazi", facts{"birthYear": 1990.0}, nil}}, []string{"bazi_wuxing", "bazi_relations", "bazi_liunian_scan"}},
		{"marriage", nil, []computedChart{{"bazi", facts{"timeBasis": "beijing", "birthYear": 1989.0}, nil}, {"bazi", facts{"timeBasis": "true_solar", "birthYear": 1991.0}, nil}}, []string{"bazi_hepan"}},
		{"qimen", nil, []computedChart{{"qimen", facts{"hour": 14}, facts{"基本信息": facts{"值使": "生门"}, "九宫盘": []any{facts{"八门": "生门", "宫位序号": 7.0}}}}}, []string{"qimen_palace"}},
		{"liuyao", nil, []computedChart{{"liuyao", facts{"numbers": []int{1, 2}, "method": "auto"}, facts{"卦盘": facts{"本卦": facts{"卦名": "风山渐"}, "变卦": facts{"卦名": "巽为风"}}}}}, []string{"liuyao_line"}},
		{"date_select", facts{"dateMode": "range", "targetDate": "2026-11-07", "endDate": "2026-11-10", "event": "搬家"}, []computedChart{{tool: "date_select"}}, []string{"almanac_select"}},
		{"date_select", facts{"dateMode": "range", "weekdayOnly": "workdays_cn"}, []computedChart{{tool: "date_select"}}, nil},
		{"tarot", nil, []computedChart{{tool: "tarot"}}, nil},
	} {
		t.Run(tc.code, func(t *testing.T) {
			var got []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					Params struct {
						Name      string
						Arguments facts
					}
				}
				if e := json.NewDecoder(r.Body).Decode(&req); e != nil {
					t.Error(e)
					return
				}
				name, a := req.Params.Name, req.Params.Arguments
				got = append(got, name)
				switch name {
				case "bazi_liunian_scan":
					if a["fromYear"] != 2026.0 || a["toYear"] != 2028.0 {
						t.Error(a)
					}
				case "bazi_hepan":
					if a["a"].(facts)["timeBasis"] != "beijing" || a["b"].(facts)["timeBasis"] != "true_solar" || a["b"].(facts)["name"] != "对方" {
						t.Error(a)
					}
				case "ziwei_palace":
					if a["palace"] != "夫妻" || a["birthYear"] != 1992.0 {
						t.Error(a)
					}
				case "almanac_select":
					if a["activity"] != "移徙" {
						t.Error(a)
					}
				case "liuyao_line":
					if a["method"] != "select" || a["numbers"] != nil || a["changedHexagramName"] != "巽为风" || a["hexagramName"] != "风山渐" {
						t.Error(a)
					}
				case "qimen_palace":
					if a["palace"] != 7.0 {
						t.Error(a)
					}
				}
				_ = json.NewEncoder(w).Encode(facts{"result": facts{"structuredContent": facts{"查询": facts{"本卦": "风山渐", "变卦": "巽为风"}, "星门神": facts{"八门": "生门"}}}})
			}))
			defer srv.Close()
			m := &reportMCP{s: &svc.ServiceContext{MCP: agent.NewMCPClient(true, srv.URL, 2)}, cache: map[string]string{}, doc: reportdoc.New()}
			data, e := m.details(context.Background(), &Report{SkillCode: tc.code}, tc.charts, tc.in)
			if e != nil || !slices.Equal(got, tc.expected) || len(data) != len(got) {
				t.Fatal(e, got, tc.expected)
			}
		})
	}
}

func TestNatalPalaceLinksInDisplayOrder(t *testing.T) {
	// Same non-circular display order as the synthetic report that failed review.
	order := []int{4, 3, 2, 1, 0, 11, 10, 8, 7, 6, 5, 9}
	names := []string{"命宫", "兄弟", "夫妻", "子女", "财帛", "疾厄", "迁移", "官禄", "田宅", "福德", "父母", "仆役"}
	rows := make([]any, 0, len(order))
	for i, index := range order {
		rows = append(rows, map[string]any{"宫位": names[i], "宫位索引": float64(index)})
	}
	chart := map[string]any{"十二宫位": rows}
	links, e := natalPalaceLinks(chart)
	if e != nil {
		t.Fatal(e)
	}
	for name, want := range map[string]palaceLinks{
		"命宫": {"迁移", [2]string{"官禄", "财帛"}},
		"官禄": {"夫妻", [2]string{"财帛", "命宫"}},
		"迁移": {"命宫", [2]string{"夫妻", "福德"}},
		"福德": {"财帛", [2]string{"迁移", "夫妻"}},
		"疾厄": {"父母", [2]string{"兄弟", "田宅"}},
	} {
		if links[name] != want {
			t.Errorf("%s got %+v want %+v", name, links[name], want)
		}
	}
	for name, link := range links {
		trines := links[link.Trines[0]].Trines
		if links[link.Opposite].Opposite != name || !slices.Contains(trines[:], name) {
			t.Error(name)
		}
	}
	for _, invalid := range []any{4.0, 12.0, -1.0, 1.5, nil} {
		rows[11].(map[string]any)["宫位索引"] = invalid
		if _, err := natalPalaceLinks(chart); err == nil {
			t.Fatal("accepted invalid natal index", invalid)
		}
	}
}
