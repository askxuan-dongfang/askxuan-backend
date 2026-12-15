package agent

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestThreeDayComparisonAcrossYearUsesOneDayMaster(t *testing.T) {
	var days []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data struct {
			Params struct {
				Name      string
				Arguments map[string]any
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			t.Error(err)
			return
		}
		if data.Params.Name == "bazi" {
			fmt.Fprint(w, `{"result":{"structuredContent":{"基本信息":{"日主":"辛"}}}}`)
			return
		}
		if data.Params.Arguments["dayMaster"] != "辛" {
			t.Error(data.Params.Name)
		}
		date := stringValue(data.Params.Arguments["date"])
		days = append(days, date)
		fmt.Fprintf(w, `{"result":{"structuredContent":{"基础与个性化坐标":{"日期":%q,"日干支":"丁卯","流日十神":"七杀"}}}}`, date)
	}))
	defer srv.Close()
	out := invokeTopic(t, NewMCPClient(true, srv.URL, 2), "fortune", `{"targetDate":"2026-01-01","fortuneMode":"personal","fortuneWindow":"three","birthDate":"1990-01-01","calendarType":"solar","birthTime":"08:30","gender":"female"}`)
	if len(days) != 3 || len(out.Charts) != 1 || len(out.Charts[0].Rows) != 3 || out.Charts[0].Rows[0][0] != "2025-12-31" || out.Charts[0].Rows[2][0] != "2026-01-02" {
		t.Fatal(days, out)
	}
}
func TestConditionalObservationsAndNameReading(t *testing.T) {
	d := invokeTopic(t, nil, "dream", `{"dream":"赶车","recurrence":"repeated","dreamChange":"这次有人带路"}`)
	if d.Rows[len(d.Rows)-1][2] != "这次有人带路" {
		t.Fatal(d)
	}
	d = invokeTopic(t, nil, "dream", `{"dream":"赶车"}`)
	if len(d.Rows) != 4 {
		t.Fatal(d)
	}
	f := invokeTopic(t, nil, "fengshui", `{"scene":"home","daylight":"glare","noise":"quiet"}`)
	if len(f.Charts) != 1 || len(f.Charts[0].Rows) != 1 || !strings.Contains(f.Charts[0].Rows[0][1], "屏幕") {
		t.Fatal(f)
	}
	n := invokeTopic(t, nil, "naming", `{"mode":"review","name":"单乐","surname":"单"}`)
	if !strings.Contains(n.Rows[0][4], "待定") || len(n.Rows[0]) != len(n.Columns) {
		t.Fatal(n)
	}
}
