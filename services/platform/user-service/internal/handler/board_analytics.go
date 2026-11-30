package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/askxuan/common"
	"github.com/askxuan/common/middleware"
	"github.com/askxuan/user-service/internal/model"
	"github.com/askxuan/user-service/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

func registerBoardAnalytics(server *rest.Server, svcCtx *svc.ServiceContext) {
	auth := middleware.AuthConfig{Secret: svcCtx.Config.Auth.AccessSecret}
	admin := func(next http.HandlerFunc) http.HandlerFunc {
		return auth.AuthFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := middleware.AdminClaimsFromCtx(r.Context())
			if claims.UserType != "admin" || claims.UserId <= 0 || !claims.HasRole("platform_super") {
				common.JsonError(w, common.ErrRoleForbidden)
				return
			}
			next(w, r)
		})
	}
	ingest := func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.AdminClaimsFromCtx(r.Context())
		var userID int64
		if claims != nil {
			if claims.UserType != "user" || claims.UserId <= 0 {
				common.JsonError(w, common.ErrRoleForbidden)
				return
			}
			userID = claims.UserId
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		decoder.DisallowUnknownFields()
		var batch model.BoardEventBatch
		if decoder.Decode(&batch) != nil || decoder.Decode(new(any)) != io.EOF || !batch.Valid(userID, time.Now()) {
			common.JsonError(w, common.ErrParam)
			return
		}
		if err := model.WriteBoardEvents(r.Context(), svcCtx.DB, batch, userID); err != nil {
			logx.WithContext(r.Context()).Errorf("record board activity: %v", err)
			common.JsonError(w, common.ErrSystem)
			return
		}
		common.Ok(w, nil)
	}
	server.AddRoutes([]rest.Route{
		{Method: http.MethodPost, Path: "/api/v1/users/analytics/events", Handler: func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") == "" {
				ingest(w, r)
				return
			}
			auth.AuthFunc(ingest)(w, r)
		}},
		{Method: http.MethodGet, Path: "/api/v1/admin/users/analytics/boards", Handler: admin(func(w http.ResponseWriter, r *http.Request) {
			days, client := r.URL.Query().Get("days"), r.URL.Query().Get("client")
			if days == "" {
				days = "7"
			}
			if (days != "7" && days != "30") || (client != "" && client != "h5" && client != "ios") {
				common.JsonError(w, common.ErrParam)
				return
			}
			n, _ := strconv.Atoi(days)
			report, err := model.ReadBoardReport(r.Context(), svcCtx.DB, n, client, time.Now())
			if err != nil {
				logx.WithContext(r.Context()).Errorf("read board activity report: %v", err)
				common.JsonError(w, common.ErrSystem)
				return
			}
			common.Ok(w, report)
		})},
		{Method: http.MethodGet, Path: "/api/v1/admin/users/analytics/user/:id", Handler: admin(func(w http.ResponseWriter, r *http.Request) {
			id, err := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
			if err != nil || id <= 0 {
				common.JsonError(w, common.ErrParam)
				return
			}
			rows, err := model.ReadUserBoardActivity(r.Context(), svcCtx.DB, id, time.Now())
			if err != nil {
				logx.WithContext(r.Context()).Errorf("read personal board activity: %v", err)
				common.JsonError(w, common.ErrSystem)
				return
			}
			common.Ok(w, rows)
		})},
	})
}
