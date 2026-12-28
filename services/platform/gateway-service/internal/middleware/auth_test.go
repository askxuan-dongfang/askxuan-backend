package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/askxuan/common"
	"github.com/golang-jwt/jwt/v5"
)

func TestBoardAnalyticsGuestBoundary(t *testing.T) {
	const path = "/api/v1/users/analytics/events"
	for _, tc := range []struct {
		method, path, bearer string
		allowed              bool
	}{
		{"POST", path, "", true},
		{"POST", path, "Bearer invalid", false},
		{"GET", path, "", false},
		{"POST", path + "/extra", "", false},
		{"GET", "/api/v1/admin/users/analytics/boards", "", false},
	} {
		called := false
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Authorization", tc.bearer)
		req.Header.Set(HeaderUserID, "999")
		h := Auth("test-secret", nil)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			called = true
			if r.Header.Get(HeaderUserID) != "" {
				t.Fatal("unverified user ID was forwarded")
			}
		}))
		h.ServeHTTP(httptest.NewRecorder(), req)
		if called != tc.allowed {
			t.Fatalf("%s %s %q: reached service %v", tc.method, tc.path, tc.bearer, called)
		}
	}
}

func TestRewardsAndMarketingGuestReadBoundary(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		public       bool
	}{
		{http.MethodGet, "/api/v1/payments/diy-benefits?materials=1,2", true},
		{http.MethodPost, "/api/v1/payments/diy-benefits", false},
		{http.MethodGet, "/api/v1/payments/diy-benefits/private", false},
		{http.MethodGet, "/api/v1/diy/creator-wallet", false},
		{http.MethodGet, "/api/v1/marketing/activities", true},
		{http.MethodGet, "/api/v1/marketing/activities/1", true},
		{http.MethodPost, "/api/v1/marketing/activities", false},
		{http.MethodPut, "/api/v1/marketing/activities/1", false},
		{http.MethodGet, "/api/v1/marketing/activities-private", false},
		{http.MethodGet, "/api/v1/admin/marketing/activities", false},
		{http.MethodPut, "/api/v1/admin/marketing/banners/1", false},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			called := false
			handler := Auth("local-test-secret", nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
			handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(tc.method, tc.path, nil))
			if called != tc.public {
				t.Fatalf("reached service=%v, expected=%v", called, tc.public)
			}
		})
	}
}

func TestCatalogTranslationGatewayUsesVerifiedDelegation(t *testing.T) {
	const secret = "catalog-gateway-test-secret"
	token, err := common.GenAccessToken(secret, common.TokenInfo{
		UserId: 1, UserType: "admin", ClientID: "platform-admin", AuthzScope: "platform",
		Roles: []string{"catalog-delegate"}, Permissions: []string{"platform.marketing.write"},
	}, 60)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		method, path  string
		bearer, allow bool
	}{
		{"GET", "/api/v1/ai/catalog-translations?kind=shop-product&ids=1", false, true},
		{"POST", "/api/v1/ai/catalog-translations?kind=shop-product&ids=1", false, false},
		{"PUT", "/api/v1/ai/admin/catalog-translations/reward-prize/1", false, false},
		{"GET", "/api/v1/ai/admin/catalog-translations/reward-prize/1", true, true},
		{"PUT", "/api/v1/ai/admin/catalog-translations/reward-prize/1", true, true},
		{"PUT", "/api/v1/ai/admin/catalog-translations/shop-product/1", true, false},
		{"PUT", "/api/v1/ai/admin/provider", true, false},
	} {
		called := false
		handler := Auth(secret, nil)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			called = true
			if tc.bearer && r.Header.Get("X-User-Permissions") != "platform.marketing.write" {
				t.Fatalf("wrong verified catalog permissions forwarded: %v", r.Header)
			}
			if !tc.bearer && r.Header.Get("X-User-Permissions") != "" {
				t.Fatal("spoofed permissions forwarded on guest route")
			}
		}))
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("X-User-Permissions", "platform.products.write")
		if tc.bearer {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		handler.ServeHTTP(httptest.NewRecorder(), req)
		if called != tc.allow {
			t.Fatalf("%s %s reached service=%t; expected %t", tc.method, tc.path, called, tc.allow)
		}
	}
}

func TestRoleAllowedForAdminPath(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		role    string
		allowed bool
	}{
		{name: "platform finance", path: "/api/v1/admin/finance/overview", role: "platform_super", allowed: true},
		{name: "temple cannot read finance", path: "/api/v1/admin/finance/overview", role: "temple_admin", allowed: false},
		{name: "master withdrawal", path: "/api/v1/admin/finance/withdrawals/apply", role: "master", allowed: true},
		{name: "master cannot audit withdrawals", path: "/api/v1/admin/finance/withdrawals/1/audit", role: "master", allowed: false},
		{name: "temple booking", path: "/api/v1/admin/bookings", role: "temple_admin", allowed: true},
		{name: "shop cannot read temple booking", path: "/api/v1/admin/bookings", role: "shop_admin", allowed: false},
		{name: "shop points", path: "/api/v1/admin/points/products", role: "shop_admin", allowed: true},
		{name: "temple cannot operate points", path: "/api/v1/admin/points/orders", role: "temple_admin", allowed: false},
		{name: "master cannot operate points", path: "/api/v1/admin/points/report", role: "master", allowed: false},
		{name: "customer cannot operate points", path: "/api/v1/admin/points/products", role: "customer", allowed: false},
		{name: "platform points", path: "/api/v1/admin/points/report", role: "platform_super", allowed: true},
		{name: "shop products", path: "/api/v1/admin/products", role: "shop_admin", allowed: true},
		{name: "master community", path: "/api/v1/admin/masters/community/posts", role: "master", allowed: true},
		{name: "temple cannot publish as master", path: "/api/v1/admin/masters/community/posts", role: "temple_admin", allowed: false},
		{name: "shop cannot configure rewards", path: "/api/v1/admin/marketing/rewards/campaigns", role: "shop_admin", allowed: false},
		{name: "platform rewards", path: "/api/v1/admin/marketing/rewards/campaigns", role: "platform_super", allowed: true},
		{name: "shop cannot configure accounts", path: "/api/v1/admin/auth/accounts", role: "shop_admin", allowed: false},
		{name: "shop logistics preserved", path: "/api/v1/admin/logistics/express", role: "shop_admin", allowed: true},
		{name: "platform override", path: "/api/v1/admin/products", role: "platform_super", allowed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := &common.CustomClaims{UserType: "admin", Roles: []string{tt.role}}
			if got := roleAllowedForAdminPath(tt.path, claims); got != tt.allowed {
				t.Fatalf("role=%s path=%s got=%v want=%v", tt.role, tt.path, got, tt.allowed)
			}
		})
	}
}

func TestServiceTokenCanCallAdminIntegrations(t *testing.T) {
	claims := &common.CustomClaims{UserType: "service", Roles: []string{"platform_service"}}
	if !roleAllowedForAdminPath("/api/v1/admin/audit/queue", claims) {
		t.Fatal("platform service token should retain integration access")
	}
}

func TestProviderSettingsRequireRealSuperAdminClaims(t *testing.T) {
	for _, tc := range []struct {
		kind, role string
		allowed    bool
	}{{"user", "customer", false}, {"admin", "shop_admin", false}, {"admin", "platform_service", false}, {"service", "platform_service", false}, {"service", "platform_super", false}, {"admin", "platform_super", true}} {
		token, err := common.GenAccessToken("settings-test-secret", common.TokenInfo{UserId: 1, UserType: tc.kind, Roles: []string{tc.role}}, 60)
		if err != nil {
			t.Fatal(err)
		}
		for _, method := range []string{"GET", "PUT", "POST"} {
			called := false
			next := Auth("settings-test-secret", nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
			r := httptest.NewRequest(method, "/api/v1/ai/admin/provider", nil)
			r.Header.Set("Authorization", "Bearer "+token)
			r.Header.Set("X-User-Type", "admin")
			r.Header.Set("X-User-Roles", "platform_super")
			next.ServeHTTP(httptest.NewRecorder(), r)
			if called != tc.allowed {
				t.Fatalf("%s %s/%s allowed=%v", method, tc.kind, tc.role, called)
			}
		}
	}
}

func TestMessageAdminGatewayAuthorization(t *testing.T) {
	const secret = "message-gateway-test-secret"
	for _, identity := range []struct {
		name, kind, role string
		masterID         int64
		refresh          bool
		platform, master bool
	}{
		{name: "anonymous"},
		{name: "customer", kind: "user", role: "customer"},
		{name: "shop", kind: "admin", role: "shop_admin"},
		{name: "temple", kind: "admin", role: "temple_admin"},
		{name: "master", kind: "admin", role: "master", masterID: 41, master: true},
		{name: "master without identity", kind: "admin", role: "master"},
		{name: "human service role", kind: "admin", role: "platform_service"},
		{name: "internal service", kind: "service", role: "platform_service"},
		{name: "service super role", kind: "service", role: "platform_super"},
		{name: "customer super role", kind: "user", role: "platform_super"},
		{name: "super without identity type", role: "platform_super"},
		{name: "super refresh", kind: "admin", role: "platform_super", refresh: true},
		{name: "master refresh", kind: "admin", role: "master", masterID: 41, refresh: true},
		{name: "platform super", kind: "admin", role: "platform_super", platform: true},
	} {
		for _, route := range []struct {
			method, path string
			master       bool
		}{
			{http.MethodPost, "/api/v1/admin/messages/push", false},
			{http.MethodGet, "/api/v1/admin/messages/push-logs", false},
			{http.MethodGet, "/api/v1/admin/messages/templates", false},
			{http.MethodPost, "/api/v1/admin/messages/templates", false},
			{http.MethodPut, "/api/v1/admin/messages/templates/1", false},
			{http.MethodGet, "/api/v1/admin/messages/master", true},
			{http.MethodPut, "/api/v1/admin/messages/master/1/read", true},
			{http.MethodGet, "/api/v1/admin/messages/master-private", false},
			{http.MethodPost, "/api/v1/admin/announcements/create", false},
		} {
			t.Run(identity.name+"/"+route.method+route.path, func(t *testing.T) {
				req := httptest.NewRequest(route.method, route.path, nil)
				if identity.name != "anonymous" {
					claims := common.CustomClaims{UserId: 7, UserType: identity.kind, Roles: []string{identity.role}, MasterID: identity.masterID, Type: "access", RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}
					if identity.refresh {
						claims.Type = "refresh"
					}
					token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
					if err != nil {
						t.Fatal(err)
					}
					req.Header.Set("Authorization", "Bearer "+token)
				}
				req.Header.Set("X-User-Id", "999")
				req.Header.Set("X-User-Type", "admin")
				req.Header.Set("X-User-Roles", "platform_super,master")
				req.Header.Set("X-Master-Id", "999")
				called := false
				rr := httptest.NewRecorder()
				Auth(secret, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true })).ServeHTTP(rr, req)
				want := identity.platform
				if route.master {
					want = identity.master
				}
				if called != want {
					t.Fatalf("reached downstream=%v want=%v body=%s", called, want, rr.Body.String())
				}
				if !want {
					var body common.Body
					if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil || body.Code == 0 {
						t.Fatalf("expected authorization error: %v %s", err, rr.Body.String())
					}
				}
			})
		}
	}
}

func TestAdminRolesCannotSubstituteIdentityDomain(t *testing.T) {
	for _, path := range []string{
		"/api/v1/admin/products", "/api/v1/admin/orders", "/api/v1/admin/diy/orders",
		"/api/v1/admin/points/products", "/api/v1/admin/marketing/coupons", "/api/v1/admin/auth/accounts",
	} {
		for _, kind := range []string{"", "user", "service", "admin"} {
			t.Run(path+"/kind="+kind, func(t *testing.T) {
				token, err := common.GenAccessToken("identity-boundary-test", common.TokenInfo{UserId: 7, UserType: kind, Roles: []string{"platform_super"}}, 60)
				if err != nil {
					t.Fatal(err)
				}
				req := httptest.NewRequest(http.MethodPost, path, nil)
				req.Header.Set("Authorization", "Bearer "+token)
				req.Header.Set("X-User-Type", "admin")
				req.Header.Set("X-User-Roles", "platform_super")
				called := false
				rr := httptest.NewRecorder()
				Auth("identity-boundary-test", nil)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })).ServeHTTP(rr, req)
				if called != (kind == "admin") {
					t.Fatalf("kind=%q reached service=%v body=%s", kind, called, rr.Body.String())
				}
			})
		}
	}
}

func TestRetiredTempleTokensAreRevokedBeforeGatewayForwarding(t *testing.T) {
	for _, role := range []string{"temple_reception", "temple_operations", "temple_finance"} {
		for _, roles := range [][]string{{role}, {role, "platform_super"}} {
			token, err := common.GenAccessToken("retired-gateway", common.TokenInfo{UserId: 7, UserType: "admin", ClientID: "temple-admin", TempleCode: "T1", TempleID: 1, Roles: roles, AuthzScope: "platform", Permissions: []string{"platform.products.read"}}, 60)
			if err != nil {
				t.Fatal(err)
			}
			for _, path := range []string{"/api/v1/admin/bookings/report", "/api/v1/auth/access", "/api/v1/bookings/journeys", "/api/v1/payments/growth/provider/rules"} {
				called := false
				r := httptest.NewRequest("GET", path, nil)
				r.Header.Set("Authorization", "Bearer "+token)
				w := httptest.NewRecorder()
				Auth("retired-gateway", nil)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })).ServeHTTP(w, r)
				var out struct {
					Code int `json:"code"`
				}
				if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
					t.Fatal(err)
				}
				if called || out.Code != 40105 {
					t.Fatalf("retired token forwarded: %v %s %d", roles, path, out.Code)
				}
			}
		}
	}
}

func TestDesignCollectionChecksSessionOnWrites(t *testing.T) {
	const secret, path = "session-fixture", "/api/v1/diy/designs"
	token, err := common.GenAccessToken(secret, common.TokenInfo{UserType: "user", UserId: 7, Roles: []string{"customer"}}, 60)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		method, token            string
		revoked, checks, allowed bool
	}{
		{"GET", "", false, false, true}, {"POST", "", false, false, false}, {"POST", token, false, true, true}, {"POST", token, true, true, false},
	} {
		checked, reached := false, false
		h := AuthWithOptions(secret, []string{path}, AuthOptions{ValidateAccess: func(_ context.Context, _ string, _ *common.CustomClaims) error {
			checked = true
			if tc.revoked {
				return common.ErrSessionRevoked
			}
			return nil
		}})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))
		r := httptest.NewRequest(tc.method, path, nil)
		if tc.token != "" {
			r.Header.Set("Authorization", "Bearer "+tc.token)
		}
		h.ServeHTTP(httptest.NewRecorder(), r)
		if checked != tc.checks || reached != tc.allowed {
			t.Fatalf("%s revoked=%v checked=%v reached=%v", tc.method, tc.revoked, checked, reached)
		}
	}
}
