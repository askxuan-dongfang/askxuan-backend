package handler

import (
	"github.com/askxuan/ai-service/internal/logic"
	"github.com/askxuan/ai-service/internal/provider"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGardenCustomerAndEphemeralPayload(t *testing.T) {
	r := httptest.NewRequest("POST", "/api/v1/ai/garden/reply", nil)
	r.Header.Set("X-User-Id", "15")
	r.Header.Set("X-User-Type", "admin")
	if _, e := resolveUserID(r, ""); e == nil {
		t.Fatal("admin cannot use a customer quota")
	}
	r.Header.Set("X-User-Type", "user")
	if id, e := resolveUserID(r, ""); e != nil || id != "15" {
		t.Fatal(e)
	}
	q := logic.GardenRequest{Character: "虚构山院", Text: "愿家人平安", Turns: []provider.Message{{Role: "assistant", Content: "你好"}}}
	if !q.Valid() {
		t.Fatal("valid turn rejected")
	}
	q.Turns[0].Role = "system"
	if q.Valid() {
		t.Fatal("unexpected authority")
	}
	q.Turns = nil
	q.Text = strings.Repeat("字", 801)
	if q.Valid() {
		t.Fatal("uncapped request")
	}
}
