package handler

import (
	"encoding/json"
	"github.com/askxuan/ai-service/internal/logic"
	"github.com/askxuan/ai-service/internal/svc"
	"github.com/askxuan/common"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
	"net/http"
	"strconv"
)

func registerCharts(server *rest.Server, base *svc.ServiceContext) {
	for _, route := range []struct{ method, path string }{{"GET", ""}, {"POST", ""}, {"GET", "/:id"}, {"DELETE", "/:id"}} {
		server.AddRoute(rest.Route{Method: route.method, Path: "/api/v1/ai/charts" + route.path, Handler: func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			user, err := resolveUserID(r, "")
			if err != nil {
				respond(w, nil, err)
				return
			}
			s := base.Runtime()
			var data any
			if route.path != "" {
				var path struct {
					ID int64 `path:"id"`
				}
				if httpx.ParsePath(r, &path) != nil || path.ID < 1 {
					respond(w, nil, common.ErrParam)
					return
				}
				if r.Method == http.MethodDelete {
					err = logic.ChartRemove(r.Context(), s, user, path.ID)
					data = map[string]int64{"id": path.ID}
				} else {
					data, err = logic.ChartGet(r.Context(), s, user, path.ID)
				}
			} else if r.Method == http.MethodPost {
				var req logic.ChartRequest
				decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32768))
				decoder.DisallowUnknownFields()
				if decoder.Decode(&req) != nil {
					respond(w, nil, common.ErrParam)
					return
				}
				s, err = s.AskRuntimeFor(r.Context(), user)
				if err == nil {
					data, err = logic.ChartSave(r.Context(), s, user, req)
				}
			} else {
				before := int64(0)
				if val := r.URL.Query().Get("before"); val != "" {
					before, err = strconv.ParseInt(val, 10, 64)
					if err != nil {
						respond(w, nil, common.ErrParam)
						return
					}
				}
				data, err = logic.ChartList(r.Context(), s, user, before)
			}
			respond(w, data, err)
		}})
	}
}
