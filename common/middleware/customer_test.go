package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/askxuan/common"
)

func TestCustomerIdentitySeparatesEqualAccountNumbers(t *testing.T) {
	const secret = "customer-boundary-fixture"
	for _, tc := range []struct {
		kind, role string
		id         int64
		allow      bool
	}{
		{"user", "customer", 7, true}, {"admin", "platform_super", 7, false}, {"admin", "customer", 7, false}, {"service", "customer", 7, false}, {"user", "", 7, false}, {"user", "customer", 0, false},
	} {
		token, err := common.GenAccessToken(secret, common.TokenInfo{UserId: tc.id, UserType: tc.kind, Roles: []string{tc.role}}, 60)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest("GET", "/api/v1/users/profile", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set("X-User-Id", "999")
		reached := false
		(&AuthConfig{Secret: secret}).CustomerFunc(func(_ http.ResponseWriter, r *http.Request) {
			reached = true
			if UserIDFromCtx(r.Context()) != 7 {
				t.Fatal("incorrect signed customer ID")
			}
		})(httptest.NewRecorder(), r)
		if reached != tc.allow {
			t.Fatalf("%+v reached=%v", tc, reached)
		}
	}
}
