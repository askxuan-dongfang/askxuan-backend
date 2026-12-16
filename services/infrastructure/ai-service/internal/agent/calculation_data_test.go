package agent

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSourceTablesAndCandidateNames(t *testing.T) {
	for _, p := range passages {
		a := []rune(p.Name)
		if len(a) != 2 || p.Book == "" || p.Chapter == "" {
			t.Fatalf("invalid name passage %+v", p)
		}
		_, right, found := strings.Cut(p.Line, string(a[0]))
		if !found || !strings.ContainsRune(right, a[1]) {
			t.Fatalf("not from original line: %+v", p)
		}
	}
	q := `{"mode":"create","surname":"陈","nameSource":"shijing","avoidChars":"伟强清","preferences":"清雅"}`
	a := invokeTopic(t, nil, "naming", q)
	b := invokeTopic(t, nil, "naming", q)
	if len(a.Rows) != 3 || len(a.Charts) != 7 {
		t.Fatalf("naming %+v", a)
	}
	for i, r := range a.Rows {
		source := a.Charts[0].Rows[i]
		if r[0] != b.Rows[i][0] || r[0] != source[0] || strings.ContainsAny(r[0], "伟强清") || !strings.HasPrefix(r[0], "陈") || !strings.HasPrefix(source[1], "《诗经》") {
			t.Fatalf("name mismatch: %v %v", r, source)
		}
	}
}

func TestWindUpstreamChartsAndCompatibility(t *testing.T) {
	for period := 1; period <= 9; period++ {
		for i := 0; i < 24; i++ {
			before, e := flyingCharts(period, float64(i*15))
			if e != nil {
				t.Fatal(e)
			}
			after, e := enhancedSpace(nil, period, float64(i*15))
			if e != nil || len(after) != 2 || len(after[1].Rows) != 8 {
				t.Fatal(period, i, e)
			}
			for j, ref := range before[0].Items {
				if after[0].Items[j] != ref {
					t.Fatalf("chart %d %d %v vs %v", period, i, after[0].Items[j], ref)
				}
			}
			sub, e := enhancedSpace(map[string]any{"flyingMethod": "substitute", "flightYear": "2026", "flightMonth": "9"}, period, float64(i*15+5))
			if e != nil || len(sub[0].Items) != 9 || !strings.Contains(sub[0].Items[4].Detail, "2026 流年 1") || !strings.Contains(sub[0].Items[4].Detail, "戌月") {
				t.Fatalf("invalid substitute chart %v", e)
			}
		}
	}
	for _, v := range []float64{0, 3, 6, 7.5, 354, 357} {
		if _, e := enhancedSpace(map[string]any{"flyingMethod": "substitute"}, 9, v); e == nil {
			t.Fatal("ambiguous direction", v)
		}
	}
	if _, e := enhancedSpace(map[string]any{"flightMonth": "1"}, 9, 180); e == nil {
		t.Fatal("accepted month without year")
	}
}

func TestExistingCatalogGainsCalculationFieldsOnce(t *testing.T) {
	for code, expected := range map[string]string{"bazi": "targetDate", "ziwei": "focusPalace", "naming": "nameSource", "fengshui": "flyingMethod", "date_select": "weekdayOnly"} {
		f := GuidedInputSchema(code, GuidedInputSchema(code, `{"fields":[]}`))
		var form InputSchema
		if json.Unmarshal([]byte(f), &form) != nil {
			t.Fatal(f)
		}
		n := 0
		for _, field := range form.Fields {
			if field.Key == expected {
				n++
			}
		}
		if n != 1 {
			t.Fatal(code, n)
		}
	}
}
