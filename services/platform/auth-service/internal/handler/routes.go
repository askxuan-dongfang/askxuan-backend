package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/askxuan/auth-service/internal/logic"
	"github.com/askxuan/auth-service/internal/svc"
	"github.com/askxuan/auth-service/internal/types"
	"github.com/askxuan/common"
	"github.com/askxuan/common/identity"
	"github.com/askxuan/common/middleware"
	"github.com/zeromicro/go-zero/core/stores/redis"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// RegisterHandlers 注册 auth 服务路由
func RegisterHandlers(server *rest.Server, svcCtx *svc.ServiceContext) {
	registerAdminAccess(server, svcCtx)
	registerAccountDetails(server, svcCtx)
	registerIdentityHandlers(server, svcCtx)
	registerSelfAccount(server, svcCtx)
	registerOnboardingHandlers(server, svcCtx)
	// CORS 中间件
	server.Use(middleware.CorsFunc)

	// ============ C端/通用认证（公开） ============
	server.AddRoutes([]rest.Route{
		{
			Method:  http.MethodPost,
			Path:    "/api/v1/auth/login",
			Handler: loginHandler(svcCtx),
		},
		{
			Method:  http.MethodPost,
			Path:    "/api/v1/auth/refresh",
			Handler: refreshHandler(svcCtx),
		},
		{
			Method:  http.MethodPost,
			Path:    "/api/v1/auth/logout",
			Handler: logoutHandler(svcCtx),
		},
		{
			Method:  http.MethodPost,
			Path:    "/api/v1/auth/admin/login",
			Handler: adminLoginHandler(svcCtx),
		},
		{
			Method:  http.MethodPost,
			Path:    "/api/v1/auth/im-token",
			Handler: imTokenHandler(svcCtx),
		},
	})

	// ============ 管理台分组（需JWT，由网关鉴权） ============
	server.AddRoutes([]rest.Route{
		// 账号管理
		{
			Method:  http.MethodGet,
			Path:    "/api/v1/admin/auth/accounts",
			Handler: adminAccountListHandler(svcCtx),
		},
		{
			Method:  http.MethodPost,
			Path:    "/api/v1/admin/auth/accounts",
			Handler: adminAccountCreateHandler(svcCtx),
		},
		{
			Method:  http.MethodPut,
			Path:    "/api/v1/admin/auth/accounts/:id",
			Handler: adminAccountUpdateHandler(svcCtx),
		},
		{
			Method:  http.MethodPut,
			Path:    "/api/v1/admin/auth/accounts/:id/status",
			Handler: adminAccountStatusHandler(svcCtx),
		},
		// 角色管理
		{
			Method:  http.MethodGet,
			Path:    "/api/v1/admin/auth/roles",
			Handler: adminRoleListHandler(svcCtx),
		},
		{
			Method:  http.MethodPost,
			Path:    "/api/v1/admin/auth/roles",
			Handler: adminRoleCreateHandler(svcCtx),
		},
		{
			Method:  http.MethodPut,
			Path:    "/api/v1/admin/auth/roles/:id",
			Handler: adminRoleUpdateHandler(svcCtx),
		},
		// 权限管理
		{
			Method:  http.MethodGet,
			Path:    "/api/v1/admin/auth/permissions",
			Handler: adminPermissionListHandler(svcCtx),
		},
	})
}

func loginHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.LoginReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		if !checkHuman(w, r, svcCtx, req.CaptchaID, req.CaptchaCode) {
			return
		}
		l := logic.NewLoginLogic(r.Context(), svcCtx)
		resp, err := l.Login(&req)
		if err != nil {
			common.JsonError(w, err)
		} else {
			common.Ok(w, resp)
		}
	}
}

func refreshHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RefreshReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		l := logic.NewRefreshLogic(r.Context(), svcCtx)
		resp, err := l.Refresh(&req)
		if err != nil {
			common.JsonError(w, err)
		} else {
			common.Ok(w, resp)
		}
	}
}

func logoutHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.LogoutReq
		_ = httpx.Parse(r, &req)
		if req.AccessToken == "" {
			req.AccessToken = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		}
		l := logic.NewLogoutLogic(r.Context(), svcCtx)
		resp, err := l.Logout(&req)
		if err != nil {
			common.JsonError(w, err)
		} else {
			common.Ok(w, resp)
		}
	}
}

// imTokenHandler 为已登录用户续签 OpenIM token。
// 身份仅从已验证的 access token 读取；忽略客户端提供的身份头。
func imTokenHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.IMTokenReq
		_ = httpx.Parse(r, &req)
		// This path is also safe when reached directly on the auth service:
		// neither a still-valid SID nor an old IM token can bypass a user ban.
		if _, _, authErr := currentHumanClaims(svcCtx, r); authErr != nil {
			common.JsonError(w, authErr)
			return
		}
		openimUserID, authErr := authenticatedIMIdentity(r, svcCtx.Config.Auth.AccessSecret, svcCtx.SessionRedis)
		if authErr != nil {
			common.JsonError(w, authErr)
			return
		}

		l := logic.NewImTokenLogic(r.Context(), svcCtx, openimUserID)
		resp, err := l.ImToken(&req)
		if err != nil {
			common.JsonError(w, err)
		} else {
			common.Ok(w, resp)
		}
	}
}

func resolveOpenIMUserID(userID, masterID string) string {
	if masterID != "" {
		return "m_" + masterID
	}
	if userID != "" {
		return "u_" + userID
	}
	return ""
}

func adminLoginHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AdminLoginReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		if !checkHuman(w, r, svcCtx, req.CaptchaID, req.CaptchaCode) {
			return
		}
		if e := svcCtx.Accounts.Challenges.Limit(r.Context(), "admin-login", strings.ToLower(req.Account), 10, 600); e != nil {
			identityError(w, e)
			return
		}
		l := logic.NewAdminLoginLogic(r.Context(), svcCtx)
		resp, err := l.AdminLogin(&req)
		if err != nil {
			common.JsonError(w, err)
		} else {
			common.Ok(w, resp)
		}
	}
}

func adminAccountListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AdminAccountListReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		l := logic.NewAdminAccountListLogic(r.Context(), svcCtx)
		resp, err := l.AdminAccountList(&req)
		if err != nil {
			common.JsonError(w, err)
		} else {
			common.Ok(w, resp)
		}
	}
}

func adminAccountCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AdminAccountCreateReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		l := logic.NewAdminAccountCreateLogic(r.Context(), svcCtx)
		resp, err := l.AdminAccountCreate(&req)
		if err != nil {
			common.JsonError(w, err)
		} else {
			common.Ok(w, resp)
		}
	}
}

func adminAccountUpdateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AdminAccountUpdateReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		l := logic.NewAdminAccountUpdateLogic(r.Context(), svcCtx)
		resp, err := l.AdminAccountUpdate(&req)
		if err != nil {
			common.JsonError(w, err)
		} else {
			common.Ok(w, resp)
		}
	}
}

func adminAccountStatusHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AdminAccountStatusReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		l := logic.NewAdminAccountStatusLogic(r.Context(), svcCtx)
		resp, err := l.AdminAccountStatus(&req)
		if err != nil {
			common.JsonError(w, err)
		} else {
			common.Ok(w, resp)
		}
	}
}

func adminRoleListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewAdminRoleListLogic(r.Context(), svcCtx)
		resp, err := l.AdminRoleList()
		if err != nil {
			common.JsonError(w, err)
		} else {
			common.Ok(w, resp)
		}
	}
}

func adminRoleCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RoleCreateReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		l := logic.NewAdminRoleCreateLogic(r.Context(), svcCtx)
		resp, err := l.AdminRoleCreate(&req)
		if err != nil {
			common.JsonError(w, err)
		} else {
			common.Ok(w, resp)
		}
	}
}

func adminRoleUpdateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RoleUpdateReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		l := logic.NewAdminRoleUpdateLogic(r.Context(), svcCtx)
		resp, err := l.AdminRoleUpdate(&req)
		if err != nil {
			common.JsonError(w, err)
		} else {
			common.Ok(w, resp)
		}
	}
}

func adminPermissionListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewAdminPermissionListLogic(r.Context(), svcCtx)
		resp, err := l.AdminPermissionList()
		if err != nil {
			common.JsonError(w, err)
		} else {
			common.Ok(w, resp)
		}
	}
}

func authenticatedIMIdentity(r *http.Request, secret string, sessions ...*redis.Redis) (string, error) {
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		return "", common.ErrUnauthorized
	}
	claims, err := common.ParseToken(secret, strings.TrimPrefix(auth, "Bearer "))
	if err != nil || claims.IsRefreshToken() {
		return "", common.ErrTokenInvalid
	}
	for _, store := range sessions {
		if store != nil && identity.CheckSession(r.Context(), store, claims.SessionID, identity.SessionDomain(claims.UserType, claims.Roles), claims.UserId) != nil {
			return "", common.ErrTokenInvalid
		}
	}
	if claims.HasRole("master_applicant") || claims.HasRole("temple_applicant") {
		return "", common.ErrForbidden
	}
	if claims.MasterID > 0 {
		return "m_" + strconv.FormatInt(claims.MasterID, 10), nil
	}
	if claims.UserId > 0 {
		return "u_" + strconv.FormatInt(claims.UserId, 10), nil
	}
	return "", common.ErrUnauthorized
}
