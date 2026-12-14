package askagent

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/askxuan/ai-service/internal/platformcatalog"
	"github.com/cloudwego/eino/schema"
)

func TestPlatformFollowUpUsesUserConstraintsAndCurrentDate(t *testing.T) {
	var got platformcatalog.Constraints
	var calls int
	input := Input{
		Question:        "那就周六下午呢？",
		PlatformHistory: []string{"建议看看香港商品", "我出生在深圳，帮我看看杭州灵隐寺明天上午能不能预约祈福，预算400元", "预算３００元"},
		Facts:           map[string]any{"birthDate": "1990-01-01"},
		Report:          &Report{Content: "未经授权的内部资料"},
		PlatformLookup: func(_ context.Context, req platformcatalog.Constraints) (platformcatalog.Result, error) {
			calls++
			got = req
			return platformcatalog.Result{Status: platformcatalog.Ready, Items: []platformcatalog.Candidate{
				{ID: "T001-S001-1", Kind: "temple_service", Title: "灵隐寺 · 祈福", Date: req.Date, ServiceCode: "S001", TempleID: "T001", SlotCode: "morning"},
				{ID: "false-kind", Kind: "product", Title: "不能冒充预约"},
			}}, nil
		},
	}
	hook := Hooks{Call: func(_ context.Context, server, name, args string, next func() (string, error)) (string, error) {
		if server != "local" || name != PlatformToolName || args != `{"kind":"temple_service","date":"2026-12-05","period":"pm"}` {
			t.Fatalf("private directory arguments reached trace: %q %q %q", server, name, args)
		}
		result, err := next()
		if result != `{"count":1,"status":"ready"}` {
			t.Fatalf("directory result was not redacted in the trace: %q", result)
		}
		return result, err
	}}
	now := time.Date(2026, 12, 2, 15, 0, 0, 0, time.UTC)
	tool := platformTurn(input, hook, now)
	if tool == nil {
		t.Fatal("platform date follow-up was not recognized")
	}
	out, err := tool.InvokableRun(context.Background(), `{"kind":"temple_service","templeName":"灵隐寺","keyword":"祈福","region":"杭州"}`)
	if err != nil || got.Kind != "temple_service" || got.TempleName != "灵隐寺" || got.Keyword != "祈福" || got.Region != "杭州" || got.Date != "2026-12-05" || got.Period != "pm" || got.BudgetCents != 30000 {
		t.Fatalf("lookup did not use the current and bounded prior constraints: %+v, %v", got, err)
	}
	if len(tool.items) != 1 || tool.items[0].SlotCode != "morning" || strings.Contains(out, "morning") || strings.Contains(out, "false-kind") {
		t.Fatalf("unvalidated result or internal activation data was published to the wrong surface: %s %+v", out, tool.items)
	}
	for _, raw := range []string{
		`{"kind":"temple_service","region":"深圳"}`,
		`{"kind":"temple_service","region":"香港"}`,
		`{"kind":"temple_service","serviceCode":"S001"}`,
		`{"kind":"temple_service","date":"1990-01-01"}`,
		`{"kind":"temple_service","period":"am"}`,
		`{"kind":"temple_service","templeName":"白云观"}`,
		`{"kind":"temple_service","customerId":"123"}`,
		`{"kind":"product"}`,
	} {
		if out, err := tool.InvokableRun(context.Background(), raw); err != nil || !strings.Contains(out, "invalid_constraints") {
			t.Fatalf("accepted unverified tool arguments: %s => %s %v", raw, out, err)
		}
	}
	if calls != 1 {
		t.Fatalf("unverified arguments were sent to directory: %d calls", calls)
	}
	input.Question = "周六下午不行"
	if followUp := platformTurn(input, hook, now); followUp == nil {
		t.Fatal("declined period lost the ongoing booking request")
	} else if reply, err := followUp.InvokableRun(context.Background(), `{"kind":"temple_service"}`); err != nil || !strings.Contains(reply, "needs_period") || calls != 1 {
		t.Fatalf("declined period reached directory: %s %v", reply, err)
	}
	input.Question = "那佛珠有什么含义？"
	if platformTurn(input, hook, now) != nil {
		t.Fatal("a cultural explanation inherited a shopping request")
	}
}

func TestNaturalBraceletMakingRequestsDoNotStartWithShopping(t *testing.T) {
	for _, test := range []struct {
		question string
		want     []string
	}{
		{"想做一条 200 元以内的素色手串", []string{"diy_editor", "diy_design"}},
		{"帮我搭配一串", []string{"diy_editor", "diy_design"}},
		{"我想买现成手串，也想自己做一条手串", []string{"diy_editor", "diy_design", "product"}},
		{"我想买一条素色手串", []string{"product"}},
	} {
		if got := platformKinds(currentPlatformScope(test.question)); !slices.Equal(got, test.want) {
			t.Errorf("%q chose %v, want %v", test.question, got, test.want)
		}
	}
}

func TestTempleSearchCanContinueIntoAvailability(t *testing.T) {
	var got platformcatalog.Constraints
	lookup := func(_ context.Context, f platformcatalog.Constraints) (platformcatalog.Result, error) {
		got = f
		return platformcatalog.Result{Status: platformcatalog.Ready}, nil
	}
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	input := Input{
		Question:        "那明天下午有祈福场次吗？",
		PlatformHistory: []string{"我想在北京找寺院"},
		PlatformLookup:  lookup,
	}
	tool := platformTurn(input, Hooks{}, now)
	if tool == nil {
		t.Fatal("the availability question is part of the temple search")
	}
	out, err := tool.InvokableRun(context.Background(), `{"kind":"temple_service","keyword":"祈福","region":"北京"}`)
	if err != nil || got.Region != "北京" || got.Keyword != "祈福" || got.Date != "2026-12-06" || got.Period != "pm" {
		t.Fatalf("did not retain the temple search location: %+v, %s, %v", got, out, err)
	}
	input.Question = "商城有哪些在售商品？"
	tool = platformTurn(input, Hooks{}, now)
	if tool == nil {
		t.Fatal("the generic shopping question should expose the catalog")
	}
	out, err = tool.InvokableRun(context.Background(), `{"kind":"product","keyword":"在售商品"}`)
	if err != nil || got.Kind != "product" || got.Keyword != "" {
		t.Fatalf("a category label should not filter product names: %+v, %s, %v", got, out, err)
	}
}

func TestPlatformCatalogOutageCannotPublishRecordsAndRetriesAreBounded(t *testing.T) {
	var calls int
	lookup := func(_ context.Context, q platformcatalog.Constraints) (platformcatalog.Result, error) {
		calls++
		if q.WristSizeMM != 164 || q.BudgetCents != 50000 || q.Style != "warm" {
			t.Errorf("unexpected editor constraints: %+v", q)
		}
		result := platformcatalog.Result{Status: platformcatalog.Degraded, Items: []platformcatalog.Candidate{{Kind: "diy_editor", ID: "editor", Title: "编辑方案"}}}
		if calls > 1 {
			return result, errors.New("upstream secret")
		}
		return result, nil
	}
	tool := platformTurn(Input{
		Question:        "想做个 DIY 手串，不要深色，换暖色，腕围16.4厘米，预算300到500元",
		PlatformHistory: []string{"想做冷色DIY手串，腕围18厘米，预算200元"},
		PlatformLookup:  lookup,
	}, Hooks{}, time.Now())
	if tool == nil {
		t.Fatal("explicit DIY request was not recognized")
	}
	for i, status := range []string{platformcatalog.Degraded, platformcatalog.Unavailable, platformcatalog.Unavailable, "limit"} {
		out, err := tool.InvokableRun(context.Background(), `{"kind":"diy_editor"}`)
		var data struct {
			Status string
		}
		if err != nil || json.Unmarshal([]byte(out), &data) != nil || data.Status != status || strings.Contains(out, "upstream secret") {
			t.Fatalf("unsafe fallback at attempt %d: %s %v", i, out, err)
		}
		if (i == 0) != (len(tool.items) == 1) {
			t.Fatalf("stale cards after attempt %d: %+v", i, tool.items)
		}
	}
	if calls != 3 {
		t.Fatalf("lookup budget was bypassed: %d", calls)
	}
}

func TestPlatformHarnessPublishesRealCardsOnly(t *testing.T) {
	input := Input{Question: "推荐些手串", Messages: []*schema.Message{schema.UserMessage("推荐些手串")}, PlatformLookup: func(_ context.Context, request platformcatalog.Constraints) (platformcatalog.Result, error) {
		if request.Kind != "product" || request.Keyword != "手串" {
			t.Fatalf("unexpected constraints: %+v", request)
		}
		return platformcatalog.Result{Status: platformcatalog.Ready, Items: []platformcatalog.Candidate{{Kind: "product", ID: "19", Title: "木质手串", Detail: "¥30"}}}, nil
	}}
	answer := map[string]any{"role": "assistant", "content": "可以查看木质手串。"}
	got, err := runFixture(t, input, &mcpStub{}, []map[string]any{toolCall(PlatformToolName, `{"kind":"product","keyword":"手串"}`), answer})
	if err != nil || got.Text != "可以查看木质手串。" || len(got.Recommendations) != 1 || got.Recommendations[0].ID != "19" {
		t.Fatalf("catalog candidate lost: %+v %v", got, err)
	}
	got, err = runFixture(t, input, &mcpStub{}, []map[string]any{answer})
	if err != nil || len(got.Recommendations) != 0 {
		t.Fatalf("recommendation inferred from model text: %+v %v", got, err)
	}
}

func TestPlatformDIYWithoutWristSizeCanReturnOnlyTheEditorEntry(t *testing.T) {
	input := Input{Question: "想做个 DIY 手串", PlatformLookup: func(_ context.Context, request platformcatalog.Constraints) (platformcatalog.Result, error) {
		if request.Kind != "diy_editor" || request.WristSizeMM != 0 || request.Keyword != "" {
			t.Fatalf("wrist size or material was invented: %+v", request)
		}
		return platformcatalog.Result{Status: platformcatalog.Ready, Items: []platformcatalog.Candidate{
			{Kind: "diy", ID: "diy", Title: "手串 DIY"},
			{Kind: "diy", ID: "unknown-route", Title: "未知入口"},
		}}, nil
	}}
	tool := platformTurn(input, Hooks{}, time.Now())
	if tool == nil {
		t.Fatal("explicit DIY request was not recognized")
	}
	if _, err := tool.InvokableRun(context.Background(), `{"kind":"diy_editor","keyword":"手串"}`); err != nil || len(tool.items) != 1 || tool.items[0].ID != "diy" {
		t.Fatalf("invalid DIY fallback: %+v %v", tool.items, err)
	}
}

func TestPlatformPolicyHidesAndBlocksDisabledKinds(t *testing.T) {
	var calls int
	input := Input{
		Question: "杭州明天下午有可预约的祈福场次吗，也推荐几个寺院？",
		PlatformCapabilities: []platformcatalog.CapabilityPolicy{
			{Code: "temple", Enabled: false, Guidance: "disabled guidance"},
			{Code: "temple_service", Enabled: true, Guidance: "verified booking guidance"},
		},
		PlatformLookup: func(_ context.Context, query platformcatalog.Constraints) (platformcatalog.Result, error) {
			calls++
			if query.Kind != "temple_service" || query.Date != "2026-12-06" || query.Period != "pm" || query.Region != "杭州" || query.Keyword != "祈福" {
				t.Fatalf("unexpected verified query: %+v", query)
			}
			return platformcatalog.Result{Status: platformcatalog.Ready, Items: []platformcatalog.Candidate{
				{Kind: "temple_service", ID: "T001:S002", Title: "祈福", Detail: "14:00", TempleID: "T001", ServiceCode: "S002", Date: query.Date, SlotCode: "PM"},
			}}, nil
		},
	}
	now := time.Date(2026, 12, 5, 3, 0, 0, 0, time.UTC)
	tool := platformTurn(input, Hooks{}, now)
	if tool == nil || !slices.Equal(tool.kinds, []string{"temple_service"}) {
		t.Fatalf("disabled kinds leaked into model choice: %+v", tool)
	}
	info, err := tool.Info(context.Background())
	if err != nil || !strings.Contains(info.Desc, "verified booking guidance") || strings.Contains(info.Desc, "disabled guidance") || strings.Contains(info.Desc, "temple（") {
		t.Fatalf("invalid tool metadata: %+v %v", info, err)
	}
	if out, err := tool.InvokableRun(context.Background(), `{"kind":"temple"}`); err != nil || !strings.Contains(out, "invalid_constraints") || calls != 0 {
		t.Fatalf("disabled platform kind executed: %s %v", out, err)
	}
	out, err := tool.InvokableRun(context.Background(), `{"kind":"temple_service","keyword":"祈福","region":"杭州"}`)
	if err != nil || calls != 1 || len(tool.items) != 1 || tool.items[0].SlotCode != "PM" || tool.items[0].TempleID != "T001" || !strings.Contains(out, "14:00") {
		t.Fatalf("verified booking retained no activatable card: %s %+v %v", out, tool.items, err)
	}
	input.PlatformCapabilities = []platformcatalog.CapabilityPolicy{}
	if platformTurn(input, Hooks{}, now) != nil {
		t.Fatal("empty registry exposed a catalog tool")
	}
	input.PlatformCapabilities = nil
	if tool := platformTurn(input, Hooks{}, now); tool == nil || !slices.Contains(tool.kinds, "temple") || !slices.Contains(tool.kinds, "temple_service") {
		t.Fatal("legacy request lost its existing platform capabilities")
	}
}
