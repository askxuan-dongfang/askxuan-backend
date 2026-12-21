package handler

import (
	"encoding/json"
	"net/http"

	"github.com/askxuan/auth-service/internal/svc"
	"github.com/askxuan/common"
	"github.com/zeromicro/go-zero/rest"
)

func registerSelfAccount(server *rest.Server, sc *svc.ServiceContext) {
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/account"},
		{http.MethodPost, "/account/username"},
		{http.MethodPost, "/password/change"},
	} {
		server.AddRoute(rest.Route{Method: route.method, Path: "/api/v1/auth" + route.path, Handler: func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			claims, _, err := currentHumanClaims(sc, r)
			if err != nil {
				common.JsonError(w, err)
				return
			}
			if claims.UserType != "user" && !claims.HasRole("master") {
				common.JsonError(w, common.ErrRoleForbidden)
				return
			}
			if sc.Accounts == nil {
				common.JsonError(w, common.ErrSystem)
				return
			}
			var input struct {
				Username string `json:"username"`
				Current  string `json:"currentPassword"`
				Next     string `json:"newPassword"`
			}
			if route.method == http.MethodPost && json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil {
				common.JsonError(w, common.ErrParam)
				return
			}
			domain, id := claims.UserType, claims.UserId
			days := sc.Config.Auth.UsernameChangeDays
			var out any
			switch route.path {
			case "/account":
				out, err = sc.Accounts.Settings(r.Context(), domain, id, days)
			case "/account/username":
				out, err = sc.Accounts.ChangeUsername(r.Context(), domain, id, input.Username, days)
			case "/password/change":
				err = sc.Accounts.ChangePassword(r.Context(), domain, id, input.Current, input.Next)
				out = map[string]bool{"success": true}
			}
			if err != nil {
				identityError(w, err)
				return
			}
			common.Ok(w, out)
		}})
	}
}
