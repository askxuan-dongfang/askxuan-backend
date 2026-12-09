// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package announcement

import (
	"net/http"
	"strings"

	"github.com/askxuan/common"
	"github.com/askxuan/message-service/internal/logic/announcement"
	"github.com/askxuan/message-service/internal/svc"
	"github.com/askxuan/message-service/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func AnnouncementListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AnnouncementListReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		audience := "all"
		if token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
			claims, err := common.ParseToken(svcCtx.Config.AuthSecret, token)
			if err == nil && claims.UserId > 0 && !claims.IsRefreshToken() && !claims.HasRetiredTempleRole() {
				switch {
				case claims.UserType == "user":
					audience = "customer"
				case claims.UserType == "admin" && claims.HasRole("master") && claims.MasterID > 0:
					audience = "master"
				case claims.UserType == "admin" && claims.HasRole("temple_admin") && claims.TempleID > 0:
					audience = "temple_admin"
				}
			}
		}
		if req.TargetAudience == "" {
			req.TargetAudience = audience
			req.IncludeAll = true
		} else if req.TargetAudience != "all" && req.TargetAudience != audience {
			httpx.OkJsonCtx(r.Context(), w, &types.AnnouncementListResp{Page: req.Page, Size: req.Size, List: []types.SystemAnnouncement{}})
			return
		}

		l := announcement.NewAnnouncementListLogic(r.Context(), svcCtx)
		resp, err := l.AnnouncementList(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
