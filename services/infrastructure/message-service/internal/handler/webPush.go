package handler

import (
	"net/http"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/askxuan/common"
	"github.com/askxuan/message-service/internal/middleware"
	"github.com/askxuan/message-service/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func webPushHandler(s *svc.ServiceContext, action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, err := middleware.NotificationOwner(r.Context())
		if err != nil {
			common.JsonError(w, err)
			return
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
		if action == http.MethodPut {
			err = s.WebPush.Subscribe(r.Context(), owner.Inbox, owner.Audience, webpush.Subscription{Endpoint: req.Endpoint, Keys: req.Keys})
		} else {
			err = s.WebPush.Unsubscribe(r.Context(), owner.Inbox, req.Endpoint)
		}
		if err != nil {
			common.JsonError(w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, map[string]bool{"enabled": action == http.MethodPut})
	}
}
