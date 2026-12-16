package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/askxuan/ai-service/internal/logic"
	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/svc"
	"github.com/askxuan/common"
	"github.com/zeromicro/go-zero/rest"
)

func registerQuota(server *rest.Server, s *svc.ServiceContext) {
	const path = "/api/v1/ai/admin/quota"
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: path, Handler: quotaHandler(s, false)},
		{Method: http.MethodPut, Path: path, Handler: quotaHandler(s, false)},
		{Method: http.MethodPut, Path: path + "/member", Handler: quotaHandler(s, true)},
	})
}

func quotaHandler(s *svc.ServiceContext, membership bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !reportPricingAdmin(r) {
			common.JsonError(w, common.ErrRoleForbidden)
			return
		}
		actor := r.Header.Get("X-User-Id")
		ctx := r.Context()
		now := time.Now()
		user := r.URL.Query().Get("userId")
		if user != "" || membership {
			id, e := strconv.ParseInt(user, 10, 64)
			if e != nil || id <= 0 || strconv.FormatInt(id, 10) != user {
				common.JsonError(w, common.ErrParamInvalid)
				return
			}
		}
		if r.Method == http.MethodPut {
			decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
			decoder.DisallowUnknownFields()
			var p model.QuotaPolicy
			var req struct {
				Days *int `json:"days"`
			}
			var data any = &p
			if membership {
				data = &req
			}
			if decoder.Decode(data) != nil || decoder.Decode(new(any)) != io.EOF {
				common.JsonError(w, common.ErrParamInvalid)
				return
			}
			var err error
			if membership {
				if req.Days == nil || *req.Days < 0 || *req.Days > 3650 {
					common.JsonError(w, common.ErrParamInvalid)
					return
				}
				until := int64(0)
				if *req.Days > 0 {
					until = now.Add(time.Duration(*req.Days) * 24 * time.Hour).Unix()
				}
				_, err = s.DB.ExecCtx(ctx, `INSERT INTO ai_quota_member(user_id,expires_at,updated_by) VALUES(?,?,?) ON DUPLICATE KEY UPDATE expires_at=VALUES(expires_at),updated_by=VALUES(updated_by)`, user, until, actor)
			} else {
				if !p.Valid() {
					common.JsonError(w, common.ErrParamInvalid)
					return
				}
				err = model.SaveQuotaPolicy(ctx, s.DB, p, actor)
			}
			if errors.Is(err, model.ErrQuotaChanged) {
				common.JsonError(w, common.NewBizError(40901, err.Error()))
				return
			}
			if err != nil {
				common.JsonError(w, common.ErrSystem)
				return
			}
		}
		data, err := logic.AdminQuota(ctx, s.DB, user, now)
		if err != nil {
			common.JsonError(w, common.ErrSystem)
			return
		}
		common.Ok(w, data)
	}
}
