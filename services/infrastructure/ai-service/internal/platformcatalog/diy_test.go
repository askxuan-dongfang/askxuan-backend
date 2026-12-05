package platformcatalog

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestDIYProposalRespectsApprovedMaterialsStockAndBudget(t *testing.T) {
	lookups := 0
	c := fixtureClient(t, func(req *http.Request) string {
		lookups++
		if req.URL.Path != "/api/v1/diy/materials" || len(req.URL.Query()) != 2 {
			t.Fatalf("unexpected request %s", req.URL)
		}
		return `{"code":0,"data":{"total":5,"list":[
		{"id":10,"name":"深色木珠","shape":"round","diameterMm":8,"unitPrice":1.50,"colorHex":"#202020","stock":24,"status":"on_shelf","category":"main_bead"},
		{"id":11,"name":"深灰水晶","shape":"round","diameterMm":8,"unitPrice":2.50,"colorHex":"#343638","stock":1,"status":"on_shelf","category":"main_bead"},
		{"id":12,"name":"浅色木珠","shape":"round","diameterMm":8,"unitPrice":0.50,"colorHex":"#EEEEEE","stock":50,"status":"on_shelf","category":"main_bead"},
		{"id":13,"name":"停售珠材","shape":"round","diameterMm":8,"unitPrice":0.25,"colorHex":"#000000","stock":50,"status":"off_shelf","category":"main_bead"},
		{"id":80,"name":"弹力绳","unitPrice":4,"stock":5,"status":"on_shelf","category":"cord"}
		]}}`
	})
	filters := Constraints{Kind: "diy_editor", WristSizeMM: 160, Style: "dark", BudgetCents: 4100}
	result, err := c.Lookup(context.Background(), filters, nil)
	if err != nil || result.Status != Ready || len(result.Items) != 1 {
		t.Fatalf("unexpected plan result %+v %v", result, err)
	}
	item := result.Items[0]
	if item.Kind != "diy_editor" || len(item.ID) != 32 || !strings.Contains(item.Detail, "深灰水晶") || item.Diy == nil {
		t.Fatalf("unexpected plan %+v", item)
	}
	plan := item.Diy
	if plan.Estimate != 4100 || plan.CordID != 80 || plan.WristSizeMM != 160 || len(plan.MaterialIDs) != 24 || plan.MaterialIDs[0] != 11 {
		t.Fatalf("unexpected layout %+v", plan)
	}
	for _, id := range plan.MaterialIDs[1:] {
		if id != 10 {
			t.Fatalf("unexpected main bead %d", id)
		}
	}
	filters.BudgetCents = 3900
	result, _ = c.Lookup(context.Background(), filters, nil)
	if len(result.Items) != 1 || result.Items[0].Kind != "diy" {
		t.Fatalf("unaffordable plan was offered: %+v", result)
	}
	filters.WristSizeMM = 0
	result, _ = c.Lookup(context.Background(), filters, nil)
	if lookups != 2 || len(result.Items) != 1 || result.Items[0].Kind != "diy" {
		t.Fatalf("missing wrist size should open only the module: %+v", result)
	}
}
