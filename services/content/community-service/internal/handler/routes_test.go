package handler

import (
	"github.com/askxuan/common"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestModeratorUsesSignedIdentity(t *testing.T) {
	const secret = "moderator-fixture"
	human := func(kind, role string) string {
		token, e := common.GenAccessToken(secret, common.TokenInfo{UserType: kind, Roles: []string{role}, UserId: 7}, 60)
		if e != nil {
			t.Fatal(e)
		}
		return token
	}
	service, _ := common.SignServiceToken(secret, "review-worker")
	other, _ := common.SignServiceToken(secret, "unrelated")
	for _, tc := range []struct{ token, worker, auditor string }{
		{"", "review-worker", ""}, {human("user", "platform_super"), "", ""}, {human("admin", "temple_admin"), "", ""}, {human("admin", "platform_super"), "", "7"}, {human("admin", "platform_service"), "", "7"}, {service, "", ""}, {other, "review-worker", ""}, {service, "review-worker", "review-worker"},
	} {
		r := httptest.NewRequest("PUT", "/api/v1/admin/platform/community/posts/1/approve", nil)
		r.Header.Set("X-User-Roles", "platform_super")
		r.Header.Set("X-User-Id", "99")
		if tc.token != "" {
			r.Header.Set("Authorization", "Bearer "+tc.token)
		}
		got := ""
		moderator(secret, tc.worker)(func(_ http.ResponseWriter, r *http.Request) { got = auditor(r) })(httptest.NewRecorder(), r)
		if got != tc.auditor {
			t.Errorf("expected %q, got %q", tc.auditor, got)
		}
	}
}
