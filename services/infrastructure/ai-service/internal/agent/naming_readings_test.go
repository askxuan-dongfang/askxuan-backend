package agent

import (
	"strings"
	"testing"
)

func TestNameOriginsAndPronunciationDisagreement(t *testing.T) {
	v, err := namingEvidence(map[string]any{"mode": "create", "surname": "陈", "nameSource": "shijing", "avoidChars": "伟强", "preferences": "清雅，喜欢清字"})
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Rows) != 3 {
		t.Fatal(v.Rows)
	}
	found := false
	for _, row := range v.Charts[0].Rows {
		if row[0] == "陈婉清" {
			found = true
			if row[2] != "婉如清扬" || row[3] != "婉为第1字、清为第3字" {
				t.Fatal(row)
			}
		}
	}
	if !found {
		t.Fatal(v.Charts[0])
	}
	for _, r := range v.Rows {
		if !strings.Contains(r[4], "待定") || !strings.Contains(r[5], "清共同读音qīng") {
			t.Fatal(r)
		}
	}
}
