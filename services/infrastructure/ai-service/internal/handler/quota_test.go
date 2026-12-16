package handler

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/askxuan/ai-service/internal/svc"
	"github.com/askxuan/common"
)

func TestQuotaAdministration(t *testing.T) {
	for _, tc := range []struct {
		kind, role, user, body string
		code                   int
	}{
		{"user", "platform_super", "42", `{"freeDaily":5}`, common.ErrRoleForbidden.Code},
		{"admin", "shop_admin", "42", `{"freeDaily":5}`, common.ErrRoleForbidden.Code},
		{"admin", "platform_super", "-1", `{"freeDaily":5}`, common.ErrParamInvalid.Code},
		{"admin", "platform_super", "42", `{}`, common.ErrParamInvalid.Code},
		{"admin", "platform_super", "", `{"revision":1,"budgetCents":-1}`, common.ErrParamInvalid.Code},
	} {
		req := httptest.NewRequest("PUT", "/api/v1/ai/admin/quota?userId="+tc.user, strings.NewReader(tc.body))
		req.Header.Set("X-User-Id", "1")
		req.Header.Set("X-User-Type", tc.kind)
		req.Header.Set("X-User-Roles", tc.role)
		out := httptest.NewRecorder()
		quotaHandler(&svc.ServiceContext{})(out, req)
		var response struct {
			Code int `json:"code"`
		}
		if json.Unmarshal(out.Body.Bytes(), &response) != nil || response.Code != tc.code {
			t.Fatal(out.Body.String())
		}
	}
}
