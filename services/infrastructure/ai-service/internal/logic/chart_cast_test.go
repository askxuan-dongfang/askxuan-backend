package logic

import (
	"encoding/json"
	"github.com/askxuan/ai-service/internal/agent"
	"testing"
	"time"
)

func TestCoinOrderAndStableLines(t *testing.T) {
	for _, v := range []struct {
		bits              []int
		original, changed string
	}{
		{[]int{1, 3, 3, 3, 3, 3}, "100000", ""},
		{[]int{0, 1, 3, 7, 4, 6}, "010110", "110010"},
		{[]int{7, 7, 7, 7, 7, 7}, "111111", "000000"},
	} {
		fields, receipt, err := coinCast(v.bits, map[string]any{"hexagramName": "忽略", "method": "auto", "timeBasis": "beijing", "yongShenTarget": "all"})
		if err != nil || len(receipt.Rows) != 6 || fields["hexagramName"] != v.original {
			t.Fatal(fields, err)
		}
		encoded, _ := json.Marshal(fields)
		raw, e := agent.BuildToolArguments("liuyao", agent.OverviewTask, string(encoded), time.Now())
		var call struct{ Method, HexagramName, ChangedHexagramName string }
		if e != nil || json.Unmarshal([]byte(raw), &call) != nil || call.Method != "select" || call.HexagramName != v.original || call.ChangedHexagramName != v.changed {
			t.Fatal(raw, e)
		}
	}
	for _, bad := range [][]int{{}, {1, 2, 3, 4, 5}, {1, 2, 3, 4, 5, 6, 0}, {1, 2, 3, 4, 5, -1}, {1, 2, 3, 4, 5, 8}} {
		if _, _, err := coinCast(bad, nil); err == nil {
			t.Fatal("accepted invalid cast", bad)
		}
	}
}
