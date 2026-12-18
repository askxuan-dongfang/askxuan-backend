package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/askxuan/payment-service/internal/cashier"
	"github.com/askxuan/payment-service/internal/svc"
	"github.com/zeromicro/go-zero/rest"
)

func TestDirectCheckoutRoutes(t *testing.T) {
	server, err := rest.NewServer(rest.RestConf{})
	if err != nil {
		t.Fatal(err)
	}
	s := &svc.ServiceContext{Cashier: &cashier.Store{Mock: true}}
	s.Config.Auth.AccessSecret = strings.Repeat("fixture", 8)
	RegisterHandlers(server, s)
	want := map[string]bool{
		"POST /api/v1/payments/callback/stripe": true,
		"POST /api/v1/payments/checkout":        true,
		"POST /api/v1/payments/checkout/status": true,
		"GET /api/v1/payments/records":          true,
		"GET /api/v1/payments/reconciliation":   true,
		"POST /api/v1/payments/reconciliation":  true,
	}
	for _, route := range server.Routes() {
		if strings.Contains(route.Path, "/wallet") || strings.Contains(route.Path, "recharge") || strings.Contains(route.Path, "/callback/") && !strings.HasSuffix(route.Path, "/stripe") {
			t.Fatalf("retired handler %s", route.Path)
		}
		delete(want, route.Method+" "+route.Path)
	}
	if len(want) > 0 {
		t.Fatal("missing checkout routes", want)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payments/callback/stripe", strings.NewReader("{}"))
	w := httptest.NewRecorder()
	stripeCallback(s)(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatal(w.Code)
	}
}
