package handler

import (
	"net/http"
	"strconv"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/askxuan/common"
	"github.com/askxuan/common/middleware"
	"github.com/askxuan/message-service/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func webPushHandler(s *svc.ServiceContext, action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.AdminClaimsFromCtx(r.Context())
		if claims == nil || claims.UserId <= 0 {
			common.JsonError(w, common.ErrUnauthorized)
			return
		}
		recipient, audience := strconv.FormatInt(claims.UserId, 10), "customer"
		if claims.UserType != "user" {
			if claims.UserType != "admin" || !claims.HasRole("master") || claims.MasterID <= 0 {
				common.JsonError(w, common.ErrForbidden)
				return
			}
			recipient, audience = "m_"+strconv.FormatInt(claims.MasterID, 10), "master"
		}
		if action == http.MethodGet {
			httpx.OkJsonCtx(r.Context(), w, map[string]string{"publicKey": s.WebPush.PublicKey()})
			return
		}

		var req struct {
			Endpoint string       `json:"endpoint"`
			Keys     webpush.Keys `json:"keys,optional"`
		}
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			common.JsonError(w, common.ErrParamInvalid)
			return
		}
		var err error
		if action == http.MethodPut {
			err = s.WebPush.Subscribe(r.Context(), recipient, audience, webpush.Subscription{Endpoint: req.Endpoint, Keys: req.Keys})
		} else {
			err = s.WebPush.Unsubscribe(r.Context(), recipient, req.Endpoint)
		}
		if err != nil {
			common.JsonError(w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, map[string]bool{"enabled": action == http.MethodPut})
	}
}
