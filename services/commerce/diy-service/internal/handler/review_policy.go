package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/askxuan/common"
	"github.com/askxuan/common/middleware"
	"github.com/askxuan/diy-service/internal/model"
	"github.com/askxuan/diy-service/internal/svc"
)

func reviewPolicy(s *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.AdminClaimsFromCtx(r.Context())
		if claims == nil || claims.UserType != "admin" || claims.UserId <= 0 || (!claims.HasRole("platform_super") && !claims.HasRole("shop_admin")) {
			common.JsonError(w, common.ErrRoleForbidden)
			return
		}
		if r.Method == http.MethodPut {
			if !claims.HasRole("platform_super") {
				common.JsonError(w, common.ErrRoleForbidden)
				return
			}
			var request struct {
				Enabled *bool `json:"enabled"`
			}
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024))
			if err != nil || json.Unmarshal(body, &request) != nil || request.Enabled == nil {
				common.JsonError(w, common.ErrParam)
				return
			}
			if err = model.SetMockReview(r.Context(), s.DB, *request.Enabled, claims.UserId); err != nil {
				common.JsonError(w, common.ErrSystem)
				return
			}
		}
		enabled, err := model.MockReviewEnabled(r.Context(), s.DB)
		if err != nil {
			common.JsonError(w, common.ErrSystem)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		common.Ok(w, map[string]bool{"enabled": enabled})
	}
}
