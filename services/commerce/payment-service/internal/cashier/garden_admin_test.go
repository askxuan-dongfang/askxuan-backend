package cashier

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func installPolicy(t *testing.T) gardenPolicy {
	t.Helper()
	path := filepath.Join(t.TempDir(), "checkout.json")
	t.Setenv("ASKXUAN_GARDEN_POLICY", path)
	p := gardenPolicy{Version: 5, Slots: []GardenSlot{{29, 0, "v13", "Asia/Kathmandu", true}, {29, 1, "v14", "Asia/Kathmandu", true}, {29, 2, "v13", "Asia/Kathmandu", false}}, Products: []GardenOffer{{GardenProduct{"new_lamp", "测试新灯", "lamp", 155, 3}, true, []string{"v13"}}, {GardenProduct{"tea", "茶", "offering", 33, 2}, false, nil}}}
	b, _ := json.Marshal(p)
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	policy, err := readGardenPolicy()
	if err != nil {
		t.Fatal(err)
	}
	return policy
}

func TestPublishedGardenCatalog(t *testing.T) {
	p := installPolicy(t)
	mock := Store{Mock: true}
	if items := mock.gardenCatalog(); len(items) != 1 || items[0].Cents != 155 || items[0].Days != 3 {
		t.Fatal(items)
	}
	card := Store{Stripe: &Stripe{}}
	card.Stripe.GardenSKUs = []string{"tea"}
	if len(card.gardenCatalog()) != 0 {
		t.Fatal("card allow list must still apply")
	}
	for _, row := range []struct {
		site, hall int
		version    int64
		sku        string
		ok         bool
	}{
		{29, 0, 5, "new_lamp", true}, {29, 1, 5, "new_lamp", false}, {29, 2, 5, "new_lamp", false}, {29, 0, 3, "new_lamp", false}, {29, 0, 0, "new_lamp", false}, {22, 0, 5, "new_lamp", false}, {29, 0, 5, "tea", false}} {
		if p.allows(GardenRequest{Site: row.site, Hall: row.hall, SKU: row.sku, Version: row.version}) != row.ok {
			t.Fatal(row)
		}
	}
	if mins, err := p.offset(29); err != nil || mins != 345 {
		t.Fatal(mins, err)
	}
	t.Setenv("ASKXUAN_GARDEN_POLICY", filepath.Join(t.TempDir(), "missing"))
	if len(mock.gardenCatalog()) != 0 {
		t.Fatal("missing policy silently accepted")
	}
}
func checkAdminGarden(t *testing.T, db sqlx.SqlConn) {
	ctx := context.Background()
	installPolicy(t)
	s := Store{DB: db, Mock: true}
	user := "ops-fixture"
	r := GardenRequest{Version: 5, SKU: "new_lamp", Site: 29, Hall: 0, RequestID: uuid.NewString(), Details: GardenDetails{Visibility: "public", Caption: "do-not-return"}}
	no, err := s.CreateGarden(ctx, user, r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Pay(ctx, user, OrderRequest{OrderNo: no, OrderType: "garden_order", Channel: "mock", ExpectedCents: 155}); err != nil {
		t.Fatal(err)
	}
	ledger := func(state string) map[string]any {
		data, err := s.GardenLedger(ctx, 1, 29, 30, state, "lamp", no)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	result := ledger("benefits")
	if len(result["items"].([]GardenOperation)) != 1 || result["totals"].([]gardenTotals)[0].Revenue != 155 {
		t.Fatal(result)
	}
	op := GardenAdminAction{No: no, Action: "extend", Cents: 156, Reason: "fixture", Days: 2}
	if s.ManageGarden(ctx, op) == nil {
		t.Fatal("wrong amount accepted")
	}
	op.Cents = 155
	if err = s.ManageGarden(ctx, op); err != nil {
		t.Fatal(err)
	}
	op.Action = "hide"
	if err = s.ManageGarden(ctx, op); err != nil {
		t.Fatal(err)
	}
	if ledger("paid")["items"].([]GardenOperation)[0].Visibility != "private" {
		t.Fatal("not hidden")
	}
	op.Action = "refund"
	if err = s.ManageGarden(ctx, op); err != nil {
		t.Fatal(err)
	}
	result = ledger("exceptions")
	if result["items"].([]GardenOperation)[0].State != "refunded" || result["totals"].([]gardenTotals)[0].Returned != 155 {
		t.Fatal(result)
	}
	if s.ManageGarden(ctx, op) == nil {
		t.Fatal("already refunded")
	}
}
