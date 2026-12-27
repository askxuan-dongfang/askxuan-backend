package messagecustomer

import (
	"context"
	"strings"
	"testing"

	"github.com/askxuan/common"
	"github.com/askxuan/common/middleware"
	"github.com/askxuan/message-service/internal/model"
	"github.com/askxuan/message-service/internal/svc"
	"github.com/askxuan/message-service/internal/types"
)

type deviceCapture struct {
	model.DeviceTokenModel
	stored  *model.DeviceToken
	removed string
}

func (d *deviceCapture) Upsert(ctx context.Context, v *model.DeviceToken) (int64, error) {
	d.stored = v
	return 1, nil
}
func (d *deviceCapture) Deactivate(_ context.Context, identity, token string) (int64, error) {
	d.removed = identity
	return 1, nil
}
func TestDeviceRegistrationUsesAuthenticatedIdentity(t *testing.T) {
	fake := &deviceCapture{}
	s := &svc.ServiceContext{DeviceTokenModel: fake}
	ctx := context.WithValue(context.Background(), middleware.CtxKeyAdminClaims, &common.CustomClaims{UserId: 42, UserType: "user"})
	req := &types.DeviceTokenRegisterReq{UserId: "attacker-chosen-user", DeviceToken: strings.Repeat("ab", 32), BundleId: "com.dongfang.customer", Environment: "sandbox"}
	if _, err := NewRegisterDeviceTokenLogic(ctx, s).RegisterDeviceToken(req); err != nil {
		t.Fatal(err)
	}
	if fake.stored.UserId != "42" || fake.stored.ChatIdentity != "u_42" {
		t.Fatal("request body overrode authenticated device owner")
	}
	req.DeviceToken = "mock-token"
	if _, err := NewRegisterDeviceTokenLogic(ctx, s).RegisterDeviceToken(req); err == nil {
		t.Fatal("mock device token accepted")
	}
	req.DeviceToken = strings.Repeat("cd", 32)
	req.BundleId = "com.askxuan.master"
	if _, err := NewRegisterDeviceTokenLogic(ctx, s).RegisterDeviceToken(req); err == nil {
		t.Fatal("customer registered master app token")
	}
	ctx = context.WithValue(ctx, middleware.CtxKeyAdminClaims, &common.CustomClaims{UserId: 42, UserType: "admin", Roles: []string{"master"}, MasterID: 7})
	if _, err := NewRegisterDeviceTokenLogic(ctx, s).RegisterDeviceToken(req); err != nil {
		t.Fatal(err)
	}
	if fake.stored.ChatIdentity != "m_7" {
		t.Fatal("master push identity was incorrect")
	}
}

func TestDeviceRolesAndRemoval(t *testing.T) {
	for _, test := range []struct {
		name     string
		claims   common.CustomClaims
		identity string
	}{
		{"customer", common.CustomClaims{UserId: 42, UserType: "user"}, "u_42"},
		{"master", common.CustomClaims{UserId: 42, UserType: "admin", Roles: []string{"master"}, MasterID: 7}, "m_7"},
		{"staff", common.CustomClaims{UserId: 42, UserType: "admin", Roles: []string{"platform_super"}}, ""},
		{"applicant", common.CustomClaims{UserId: 42, UserType: "admin", Roles: []string{"master_applicant"}, MasterID: 7}, ""},
		{"unbound", common.CustomClaims{UserId: 42, UserType: "admin", Roles: []string{"master"}}, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			fake := &deviceCapture{}
			s := &svc.ServiceContext{DeviceTokenModel: fake}
			ctx := context.WithValue(t.Context(), middleware.CtxKeyAdminClaims, &test.claims)
			token := strings.Repeat("cd", 32)
			if test.identity == "" {
				if _, err := NewRegisterDeviceTokenLogic(ctx, s).RegisterDeviceToken(&types.DeviceTokenRegisterReq{
					DeviceToken: token, BundleId: "com.dongfang.customer",
				}); err == nil || fake.stored != nil {
					t.Fatal("unrelated identity registered as customer")
				}
			}
			_, err := NewUnbindDeviceTokenLogic(ctx, s).UnbindDeviceToken(&types.DeviceTokenUnbindReq{UserId: "1000", DeviceToken: token})
			if (err == nil) != (test.identity != "") || fake.removed != test.identity {
				t.Fatal("unbind did not use authenticated owner")
			}
		})
	}
}
