package platformcatalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type catalogFixture func(*http.Request) (*http.Response, error)

func (f catalogFixture) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func fixtureClient(t *testing.T, answer func(*http.Request) string) *Client {
	t.Helper()
	c, err := New("http://127.0.0.1:8080")
	if err != nil {
		t.Fatal(err)
	}
	c.now = func() time.Time { return time.Date(2026, 12, 5, 10, 30, 0, 0, bookingZone) }
	c.http.Transport = catalogFixture(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet || req.Body != nil || req.Header.Get("Authorization") != "" || req.Header.Get("X-User-Id") != "" {
			t.Fatalf("unexpected request to catalog: %s %s", req.Method, req.URL.Path)
		}
		body := answer(req)
		if body == "" {
			return nil, errors.New("fixture service offline")
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
	})
	return c
}

const activeTemple = `{"id":"T001","name":"白云观","regionName":"北京市","authStatus":"certified","platformStatus":"normal","shelfStatus":"on_shelf","serviceCodes":["S001"]}`
const retiredTemple = `{"id":"T003","name":"停用观","regionName":"北京市","authStatus":"certified","platformStatus":"normal","shelfStatus":"off_shelf","serviceCodes":["S001"]}`
const activeMaster = `{"id":"W001","dharmaName":"明心师傅","regionName":"广东省广州","authStatus":"已认证","platformStatus":"normal","shelfStatus":"on_shelf","consultEnabled":true}`

func TestTempleAndDatedServiceUsePublicCatalogAndMatchingAvailability(t *testing.T) {
	calls := 0
	c := fixtureClient(t, func(req *http.Request) string {
		switch req.URL.Path {
		case "/api/v1/temples":
			if q := req.URL.Query(); q.Get("region") != "" || q.Has("keyword") || q.Get("serviceCode") != "S001" {
				t.Fatalf("unexpected directory filters: %s", req.URL.RawQuery)
			}
			return `{"code":0,"data":{"list":[` + retiredTemple + `,` + activeTemple + `],"total":2}}`
		case "/api/v1/temples/T001/services":
			return `{"code":0,"data":{"list":[{"templeCode":"T001","serviceCode":"S001","serviceName":"祈福","price":98,"status":"on_shelf"}, {"templeCode":"T001","serviceCode":"S002","serviceName":"下架","price":1,"status":"off_shelf"}]}}`
		case "/api/v1/bookings/availability":
			calls++
			if q := req.URL.Query(); q.Get("templeId") != "T001" || q.Get("serviceId") != "S001" || q.Get("date") != "2026-12-05" || len(q) != 3 {
				t.Fatalf("unexpected availability filters: %s", req.URL.RawQuery)
			}
			return `{"code":0,"data":{"templeId":"T001","serviceId":"S001","bookingDate":"2026-12-05","serviceFee":88,"slots":[
			{"slotCode":"LAPSED","timeRange":"09:00:00-10:00:00","available":true,"remaining":2},
			{"slotCode":"FULL","timeRange":"10:45-11:00","available":true,"remaining":0},
			{"slotCode":"AM","timeRange":"11:00-12:00","available":true,"remaining":2},
			{"slotCode":"PM","timeRange":"13:30-14:00","available":true,"remaining":2},
			{"slotCode":"EVENING","timeRange":"18:00-18:30","available":true,"remaining":1}
			]}}`
		default:
			t.Fatal("unexpected path: " + req.URL.Path)
			return ""
		}
	})
	out, err := c.Lookup(context.Background(), Constraints{Kind: "temple", Keyword: "白云", Region: "北京", ServiceCode: "S001"}, nil)
	if err != nil || out.Status != Ready || len(out.Items) != 1 || out.Items[0].ID != "T001" || calls != 0 {
		t.Fatalf("wrong temple result: %+v %v", out, err)
	}
	filters := Constraints{Kind: "temple_service", TempleName: "白云观", Keyword: "祈福", Region: "北京", ServiceCode: "S001", Date: "2026-12-05", Period: "pm", BudgetCents: 9000}
	out, err = c.Lookup(context.Background(), filters, nil)
	if err != nil || out.Status != Ready || len(out.Items) != 1 || calls != 1 {
		t.Fatalf("wrong dated service result: %+v %v", out, err)
	}
	item := out.Items[0]
	if item.ID != "T001:S001" || item.TempleID != "T001" || item.ServiceCode != "S001" || item.Date != filters.Date || item.SlotCode != "PM" || !strings.Contains(item.Detail, "¥88.00") {
		t.Fatalf("incorrect verified target: %+v", item)
	}
	filters.Period = "am"
	out, err = c.Lookup(context.Background(), filters, nil)
	if err != nil || out.Status != Ready || len(out.Items) != 1 || out.Items[0].SlotCode != "AM" {
		t.Fatalf("requested morning slot was ignored: %+v %v", out, err)
	}
	filters.Period = "evening"
	out, err = c.Lookup(context.Background(), filters, nil)
	if err != nil || out.Status != Ready || len(out.Items) != 1 || out.Items[0].SlotCode != "EVENING" {
		t.Fatalf("requested evening slot was ignored: %+v %v", out, err)
	}
	filters.Keyword = "白云观"
	out, err = c.Lookup(context.Background(), filters, nil)
	if err != nil || out.Status != Ready || len(out.Items) != 0 || calls != 3 {
		t.Fatalf("temple name was treated as a requested service: %+v %v", out, err)
	}
	filters.Date = "2026-12-12"
	out, err = c.Lookup(context.Background(), filters, nil)
	if err != nil || out.Status != Ready || len(out.Items) != 0 || calls != 3 {
		t.Fatalf("unselectable date was sent to availability: %+v %v", out, err)
	}
}

func TestTempleServiceDropsStaleAndMismatchedAvailability(t *testing.T) {
	for _, test := range []struct{ name, reply, status string }{
		{"service was removed", `{"code":40414,"message":"未提供该服务"}`, Ready},
		{"all slots are full", `{"code":0,"data":{"templeId":"T001","serviceId":"S001","bookingDate":"2026-12-06","serviceFee":50,"slots":[{"slotCode":"AM","available":false,"remaining":0}]}}`, Ready},
		{"wrong date", `{"code":0,"data":{"templeId":"T001","serviceId":"S001","bookingDate":"2026-12-05","serviceFee":50,"slots":[]}}`, Unavailable},
		{"upstream outage", `{"code":50001,"message":"sensitive detail"}`, Unavailable},
	} {
		t.Run(test.name, func(t *testing.T) {
			c := fixtureClient(t, func(req *http.Request) string {
				switch req.URL.Path {
				case "/api/v1/temples/T001":
					return `{"code":0,"data":{"temple":` + activeTemple + `,"services":[{"templeCode":"T001","serviceCode":"S001","serviceName":"祈福","price":50,"status":"on_shelf"}]}}`
				case "/api/v1/bookings/availability":
					return test.reply
				default:
					t.Fatal("unexpected path: " + req.URL.Path)
					return ""
				}
			})
			out, err := c.Lookup(context.Background(), Constraints{Kind: "temple_service", TempleID: "T001", ServiceCode: "S001", Date: "2026-12-06"}, nil)
			if err != nil || out.Status != test.status || len(out.Items) != 0 {
				t.Fatalf("stale candidate escaped: %+v %v", out, err)
			}
		})
	}
}

func TestMasterRequiresConsultQuoteAndReportsPartialOutage(t *testing.T) {
	c := fixtureClient(t, func(req *http.Request) string {
		if req.URL.Path == "/api/v1/masters" {
			return `{"code":0,"data":{"list":[` + activeMaster + `,` + strings.Replace(activeMaster, "W001", "W002", 1) + `,` + strings.Replace(activeMaster, "W001", "W003", 1) + `],"total":3}}`
		}
		if req.URL.Path != "/api/v1/consultations/quote" {
			t.Fatal("unexpected path: " + req.URL.Path)
		}
		switch req.URL.Query().Get("masterId") {
		case "W001":
			return `{"code":0,"data":{"masterId":"W001","masterName":"明心师傅","enabled":true,"consultFee":85}}`
		case "W002":
			return `{"code":0,"data":{"masterId":"W002","masterName":"不可咨询","enabled":false,"consultFee":10}}`
		case "W003":
			return ""
		default:
			t.Fatal("unexpected consultation quote target")
			return ""
		}
	})
	out, err := c.Lookup(context.Background(), Constraints{Kind: "master", Region: "广州", BudgetCents: 8500}, nil)
	if err != nil || out.Status != Degraded || len(out.Items) != 1 || out.Items[0].ID != "W001" || out.Items[0].Detail != "即时咨询 · ¥85.00" {
		t.Fatalf("wrong master result: %+v %v", out, err)
	}
}

func TestProductsPreferInStockInventoryAndLabelExperienceFallback(t *testing.T) {
	c := fixtureClient(t, func(req *http.Request) string {
		if req.URL.Path != "/api/v1/products" || req.URL.Query().Get("keyword") != "檀香" || req.URL.Query().Get("inStock") != "true" || req.URL.Query().Get("sort") != "price_asc" {
			t.Fatalf("missing stock or keyword filter: %s", req.URL.String())
		}
		return `{"code":0,"data":{"list":[
		{"id":11,"name":"体验香","status":"on_shelf","isExperience":true,"stock":1,"price":35},
		{"id":12,"name":"旧香","status":"off_shelf","stock":1,"price":35},
		{"id":13,"name":"售罄","status":"on_shelf","stock":0,"price":35},
		{"id":14,"name":"待补价格","status":"on_shelf","stock":2},
		{"id":15,"name":"名贵香","status":"on_shelf","stock":1,"price":120},
		{"id":16,"name":"山檀香","status":"on_shelf","stock":1,"price":40.5,"description":"https://example.com/private"}
		],"total":6}}`
	})
	out, err := c.Lookup(context.Background(), Constraints{Kind: "product", Keyword: "檀香", BudgetCents: 4050}, nil)
	if err != nil || out.Status != Ready || len(out.Items) != 1 || out.Items[0].ID != "16" || !strings.Contains(out.Items[0].Detail, "¥40.50") {
		t.Fatalf("unverified product: %+v %v", out, err)
	}
	encoded, _ := json.Marshal(out)
	if strings.Contains(string(encoded), "example.com") {
		t.Fatalf("encoded product leaked source URL: %s", encoded)
	}
	out, err = c.Lookup(context.Background(), Constraints{Kind: "product", Keyword: "檀香", BudgetCents: 3800}, nil)
	if err != nil || len(out.Items) != 1 || out.Items[0].ID != "11" || !strings.Contains(out.Items[0].Detail, "模拟流程") {
		t.Fatalf("experience fallback must be labeled: %+v %v", out, err)
	}
}

func TestDIYUsesPublicationsAndFallsBackOnlyOnUsableCatalog(t *testing.T) {
	for _, test := range []struct{ title, reply, status, kind string }{
		{"only public publication", `{"code":0,"data":{"list":[{"id":4,"name":"草稿","status":"private","publication":{"id":8,"materialFee":0}},{"id":5,"name":"旧版","status":"public"},{"id":6,"name":"公开手串","status":"public","publication":{"id":9,"materialFee":18}}]}}`, Ready, "diy_design"},
		{"no public match", `{"code":0,"data":{"list":[]}}`, Ready, "diy"},
		{"broken catalog envelope", `{"data":{"list":[]}}`, Unavailable, ""},
		{"catalog unavailable", `{"code":50001,"message":"internal failure"}`, Unavailable, ""},
	} {
		t.Run(test.title, func(t *testing.T) {
			c := fixtureClient(t, func(req *http.Request) string {
				if req.URL.Path != "/api/v1/diy/designs" || req.URL.Query().Get("keyword") != "木珠" {
					t.Fatalf("incorrect design query: %s", req.URL.String())
				}
				return test.reply
			})
			out, err := c.Lookup(context.Background(), Constraints{Kind: "diy_design", Keyword: "木珠"}, nil)
			if err != nil || out.Status != test.status || (test.kind == "" && len(out.Items) != 0) ||
				(test.kind != "" && (len(out.Items) != 1 || out.Items[0].Kind != test.kind)) {
				t.Fatalf("wrong DIY lookup: %+v %v", out, err)
			}
		})
	}
}

func TestReadyTopicLookupDoesNotUseHTTPOrRevealCallbackFailure(t *testing.T) {
	var c *Client
	q := Constraints{Kind: "topic", Keyword: "塔罗", BudgetCents: 2300}
	out, err := c.Lookup(context.Background(), q, func(context.Context) ([]Topic, error) {
		return []Topic{{Code: "taluo", Title: "塔罗报告", Ready: true, PriceCents: 2100},
			{Code: "disabled", Title: "塔罗旧版", PriceCents: 500}, {Code: "expensive", Title: "塔罗报告专业版", Ready: true, PriceCents: 3000},
			{Code: "../topics", Title: "塔罗报告", Ready: true, PriceCents: 500}}, nil
	})
	if err != nil || out.Status != Ready || len(out.Items) != 1 || out.Items[0].ID != "taluo" {
		t.Fatalf("unexpected eligible topics: %+v %v", out, err)
	}
	out, err = c.Lookup(context.Background(), q, func(context.Context) ([]Topic, error) { return nil, fmt.Errorf("private credentials error") })
	if err != nil || out.Status != Unavailable || len(out.Items) != 0 {
		t.Fatalf("topic error leaked: %+v %v", out, err)
	}
}

func TestCatalogRejectsInvalidFiltersOriginsAndRedirects(t *testing.T) {
	for _, origin := range []string{"https://example.com", "http://127.0.0.1:8080/proxy", "http://user@127.0.0.1:8080", "http://askxuan-gateway-service:8080?target=elsewhere"} {
		if _, err := New(origin); err == nil {
			t.Fatalf("untrusted catalog origin accepted: %s", origin)
		}
	}
	c, err := New("")
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	c.http.Transport = catalogFixture(func(req *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: http.StatusTemporaryRedirect, Header: http.Header{"Location": {"https://example.com/extra"}}, Body: http.NoBody}, nil
	})
	for _, f := range []Constraints{
		{Kind: "temple_service", TempleID: "../T001"}, {Kind: "temple_service", Date: "2026-02-29"},
		{Kind: "temple_service", Period: "pm"}, {Kind: "temple_service", Date: "2026-12-05", Period: "whenever"}, {Kind: "master", TempleName: "白云观"},
		{Kind: "product", Keyword: "https://private"}, {Kind: "product", BudgetCents: -1}, {Kind: "master", Date: "2026-12-06"},
		{Kind: "diy_editor", WristSizeMM: 139}, {Kind: "diy_editor", Style: "not a style"}, {Kind: "payment"},
	} {
		if _, err := c.Lookup(context.Background(), f, nil); !errors.Is(err, ErrInvalidConstraints) {
			t.Fatalf("invalid filter was accepted: %+v %v", f, err)
		}
	}
	out, err := c.Lookup(context.Background(), Constraints{Kind: "product"}, nil)
	if calls != 1 || err != nil || out.Status != Unavailable || len(out.Items) != 0 {
		t.Fatalf("unexpected redirect handling: calls=%d %+v %v", calls, out, err)
	}
}
