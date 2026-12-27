package middleware

import (
	"context"
	"net/http"
	"strconv"

	"github.com/askxuan/common"
	commonauth "github.com/askxuan/common/middleware"
)

// AdminRoleFunc runs after JWT authentication and reads only verified claims.
// Internal notification consumers use MQ and do not require management HTTP access.
func AdminRoleFunc(role string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			userType, _ := r.Context().Value(commonauth.CtxKeyUserType).(string)
			if userType != "admin" || commonauth.UserIDFromCtx(r.Context()) <= 0 {
				common.JsonError(w, common.ErrRoleForbidden)
				return
			}
			if role == "master" && commonauth.MasterIDFromCtx(r.Context()) <= 0 {
				common.JsonError(w, common.ErrRoleForbidden)
				return
			}
			for _, actual := range commonauth.RolesFromCtx(r.Context()) {
				if actual == role {
					next(w, r)
					return
				}
			}
			common.JsonError(w, common.ErrRoleForbidden)
		}
	}
}

// The inbox uses bare customer IDs and m_<master ID>. APNs also needs the
// role-qualified device identity and the actual login user ID.
type PushIdentity struct {
	UserID, Inbox, Device, Audience string
}

func NotificationOwner(ctx context.Context) (PushIdentity, error) {
	claims := commonauth.AdminClaimsFromCtx(ctx)
	if claims == nil || claims.UserId <= 0 {
		return PushIdentity{}, common.ErrUnauthorized
	}
	user := strconv.FormatInt(claims.UserId, 10)
	if claims.UserType == "user" {
		return PushIdentity{UserID: user, Inbox: user, Device: "u_" + user, Audience: "customer"}, nil
	}
	if claims.UserType == "admin" && claims.HasRole("master") && claims.MasterID > 0 {
		master := "m_" + strconv.FormatInt(claims.MasterID, 10)
		return PushIdentity{UserID: user, Inbox: master, Device: master, Audience: "master"}, nil
	}
	return PushIdentity{}, common.ErrForbidden
}
