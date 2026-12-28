package middleware

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/askxuan/common"
	"github.com/askxuan/common/adminpolicy"
)

// 网关透传给下游服务的请求头
const (
	HeaderUserID     = "X-User-Id"
	HeaderUserMobile = "X-User-Mobile"
	HeaderUserType   = "X-User-Type"
	HeaderRoles      = "X-User-Roles"
	HeaderClientID   = "X-Client-Id"
	HeaderTempleID   = "X-Temple-Id"
	HeaderTempleCode = "X-Temple-Code"
	HeaderMasterID   = "X-Master-Id"
)

type adminRoleRule struct {
	prefix string
	roles  []string
}

// Order matters: more specific routes must precede their parent prefixes.
var adminRoleRules = []adminRoleRule{
	{prefix: "/api/v1/admin/finance/withdrawals/apply", roles: []string{"master"}},
	{prefix: "/api/v1/admin/platform/", roles: []string{"platform_super"}},
	{prefix: "/api/v1/admin/masters/", roles: []string{"master"}},
	{prefix: "/api/v1/admin/temples/", roles: []string{"temple_admin"}},
	{prefix: "/api/v1/admin/reviews", roles: []string{"temple_admin", "master"}},
	{prefix: "/api/v1/admin/bookings", roles: []string{"temple_admin"}},
	{prefix: "/api/v1/admin/points", roles: []string{"shop_admin"}},
	{prefix: "/api/v1/admin/products", roles: []string{"shop_admin"}},
	{prefix: "/api/v1/admin/diy", roles: []string{"shop_admin"}},
	{prefix: "/api/v1/admin/orders", roles: []string{"shop_admin"}},
	{prefix: "/api/v1/admin/logistics", roles: []string{"shop_admin"}},
	{prefix: "/api/v1/admin/files", roles: []string{"platform_super"}},
	{prefix: "/api/v1/admin/auth", roles: []string{"platform_super"}},
	{prefix: "/api/v1/admin/users", roles: []string{"platform_super"}},
	{prefix: "/api/v1/admin/finance", roles: []string{"platform_super"}},
	{prefix: "/api/v1/admin/audit", roles: []string{"platform_super"}},
	{prefix: "/api/v1/admin/marketing", roles: []string{"platform_super"}},
	{prefix: "/api/v1/admin/announcements", roles: []string{"platform_super"}},
}

func roleAllowedForAdminPath(path string, claims *common.CustomClaims) bool {
	// Master inbox routes are more specific than platform message management.
	if path == "/api/v1/admin/messages/master" || strings.HasPrefix(path, "/api/v1/admin/messages/master/") {
		return claims.UserType == "admin" && claims.HasRole("master") && claims.MasterID > 0
	}
	if path == "/api/v1/admin/messages" || strings.HasPrefix(path, "/api/v1/admin/messages/") ||
		path == "/api/v1/admin/announcements" || strings.HasPrefix(path, "/api/v1/admin/announcements/") {
		// Internal notifications use MQ, not these human management endpoints.
		return claims.UserType == "admin" && claims.HasRole("platform_super")
	}
	// Provider credentials are restricted to human platform super administrators.
	if path == "/api/v1/ai/admin" || strings.HasPrefix(path, "/api/v1/ai/admin/") {
		return claims.UserType == "admin" && claims.HasRole("platform_super")
	}
	// Internal service tokens retain access to administrative integration APIs.
	if claims.UserType == "service" && claims.HasRole("platform_service") {
		return true
	}
	// Roles alone never establish an administrator identity, including legacy claims.
	if claims.UserType != "admin" {
		return false
	}
	for _, rule := range adminRoleRules {
		if path == strings.TrimSuffix(rule.prefix, "/") || strings.HasPrefix(path, rule.prefix) {
			if claims.HasRole("platform_super") {
				return true
			}
			for _, role := range rule.roles {
				if claims.HasRole(role) {
					return true
				}
			}
			return false
		}
	}
	return claims.IsAdmin() || claims.HasRole("master")
}

// Auth 全局 JWT 鉴权中间件
// - 公开 GET 允许访客访问；携带 token 时验证并透传身份（GET 白名单支持子路径）
// - 校验 Authorization: Bearer <token>，解析后将用户信息注入请求头透传下游
// - /api/v1/admin/* 路径额外校验管理台角色
type AuthOptions struct {
	SessionChecks  []func(context.Context, *common.CustomClaims) error
	ValidateAccess func(context.Context, string, *common.CustomClaims) error
	Recorder       OperationRecorder
	// RecheckInterval bounds long-running human requests without extra reads on short ones.
	RecheckInterval time.Duration
}

func Auth(secret string, noAuthPaths []string, checks ...func(context.Context, *common.CustomClaims) error) func(http.Handler) http.Handler {
	return AuthWithOptions(secret, noAuthPaths, AuthOptions{SessionChecks: checks})
}
func AuthWithOptions(secret string, noAuthPaths []string, options AuthOptions) func(http.Handler) http.Handler {
	whitelist := append(append([]string{}, noAuthPaths...), "/api/v1/reviews", "/api/v1/auth/options", "/api/v1/auth/captcha", "/api/v1/auth/email/code", "/api/v1/auth/email/register", "/api/v1/auth/password/reset", "/api/v1/auth/work/register", "/api/v1/auth/work/activate")

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Only verified JWT claims may establish a downstream identity, including
			// on public routes. Never retain client-supplied identity headers.
			for _, header := range []string{HeaderUserID, HeaderUserMobile, HeaderUserType, HeaderRoles, HeaderClientID, HeaderTempleID, HeaderTempleCode, HeaderMasterID, "X-User-Permissions", "X-Authz-Scope", "X-Admin-Audit-Pending"} {
				r.Header.Del(header)
			}
			// These handlers verify object-scoped transfer grants; sharing uses a separate read-only route.
			if strings.HasPrefix(r.URL.Path, "/api/v1/media/shared/") && r.Method == http.MethodGet {
				next.ServeHTTP(w, r)
				return
			}
			if tail, ok := strings.CutPrefix(r.URL.Path, "/api/v1/media/transfer/"); ok && (r.Method == http.MethodGet || r.Method == http.MethodPut) {
				if id, err := strconv.ParseInt(tail, 10, 64); err == nil && id > 0 && strconv.FormatInt(id, 10) == tail {
					next.ServeHTTP(w, r)
					return
				}
			}

			publicRead := false
			if r.Method == http.MethodGet {
				publicRead = r.URL.Path == "/api/v1/payments/diy-benefits" || r.URL.Path == "/api/v1/ai/catalog-translations" || r.URL.Path == "/api/v1/payments/growth/public/rules" ||
					r.URL.Path == "/api/v1/marketing/activities" || strings.HasPrefix(r.URL.Path, "/api/v1/marketing/activities/")
				for _, p := range whitelist {
					if r.URL.Path == p || strings.HasPrefix(r.URL.Path, p+"/") {
						publicRead = true
						break
					}
				}
			} else if r.Method == http.MethodPost {
				switch r.URL.Path {
				case "/api/v1/auth/email/login", "/api/v1/auth/google/start", "/api/v1/auth/google/finish", "/api/v1/auth/google/unlink":
					next.ServeHTTP(w, r)
					return
				case "/api/v1/auth/login", "/api/v1/auth/admin/login", "/api/v1/auth/refresh",
					"/api/v1/users/register", "/api/v1/auth/email/code", "/api/v1/auth/email/register",
					"/api/v1/auth/password/reset", "/api/v1/auth/work/register", "/api/v1/auth/work/activate",
					"/api/v1/payments/callback/stripe", "/openim/webhook", "/api/v1/im":
					for _, p := range whitelist {
						if r.URL.Path == p {
							next.ServeHTTP(w, r)
							return
						}
					}
				}
			}
			anonymousAnalytics := r.Method == http.MethodPost && r.URL.Path == "/api/v1/users/analytics/events"
			if (publicRead || anonymousAnalytics) && r.Header.Get("Authorization") == "" {
				next.ServeHTTP(w, r)
				return
			}
			// 解析 token
			auth := r.Header.Get("Authorization")
			if !strings.HasPrefix(auth, "Bearer ") {
				common.JsonError(w, common.ErrUnauthorized)
				return
			}
			tokenStr := strings.TrimPrefix(auth, "Bearer ")
			claims, err := common.ParseToken(secret, tokenStr)
			if err != nil {
				common.JsonError(w, common.ErrTokenInvalid)
				return
			}
			if claims.IsRefreshToken() || (claims.UserType != "user" && claims.UserType != "admin" && claims.UserType != "service") || (claims.UserType != "service" && claims.UserId <= 0) {
				common.JsonError(w, common.ErrTokenInvalid)
				return
			}
			if anonymousAnalytics && claims.UserType != "user" {
				common.JsonError(w, common.ErrRoleForbidden)
				return
			}

			if claims.HasRetiredTempleRole() {
				common.JsonError(w, common.ErrSessionRevoked)
				return
			}

			audited, finish, auditErr := auditBegin(r.Context(), r, claims, options.Recorder, w)
			if auditErr != nil {
				common.JsonError(w, common.ErrSystem)
				return
			}
			w = audited
			defer finish()
			if (claims.UserType == "admin" || claims.UserType == "user") && options.ValidateAccess != nil {
				if err := options.ValidateAccess(r.Context(), tokenStr, claims); err != nil {
					common.JsonError(w, err)
					return
				}
			}

			if claims.UserType != "service" {
				for _, check := range options.SessionChecks {
					if e := check(r.Context(), claims); e != nil {
						if e == common.ErrSessionRevoked || e == common.ErrDependencyUnavailable {
							common.JsonError(w, e)
						} else {
							common.JsonError(w, common.ErrTokenInvalid)
						}
						return
					}
				}
			}
			if (claims.HasRole("master_applicant") || claims.HasRole("temple_applicant")) && !strings.HasPrefix(r.URL.Path, "/api/v1/auth/onboarding") && r.URL.Path != "/api/v1/auth/logout" {
				common.JsonError(w, common.ErrRoleForbidden)
				return
			}
			// 管理台/工作台路径角色校验：/api/v1/admin/* 需要管理台角色，法师工作台也使用该前缀
			_, catalogTranslation := adminpolicy.CatalogTranslationKind(r.URL.Path)
			if strings.HasPrefix(r.URL.Path, "/api/v1/admin/") || r.URL.Path == "/api/v1/ai/admin" || strings.HasPrefix(r.URL.Path, "/api/v1/ai/admin/") {
				allowed := roleAllowedForAdminPath(r.URL.Path, claims)
				if catalogTranslation {
					allowed = adminpolicy.CatalogTranslationAccess(r.Method, r.URL.Path, claims.UserType, claims.ClientID, claims.AuthzScope, claims.Roles, claims.Permissions)
				} else if claims.UserType == "admin" && claims.ClientID == "platform-admin" && claims.AuthzScope == "platform" && len(claims.Roles) == 1 && !adminpolicy.Builtin(claims.Roles[0]) {
					allowed = adminpolicy.Allowed(r.Method, r.URL.Path, claims.Permissions)
				}
				if !allowed {
					common.JsonError(w, common.ErrRoleForbidden)
					return
				}
			}

			if !(r.Method == http.MethodGet && r.URL.Path == "/api/v1/payments/growth/public/rules") && strings.HasPrefix(r.URL.Path, "/api/v1/payments/growth/") && !growthRoleAllowed(r.URL.Path, claims) {
				common.JsonError(w, common.ErrRoleForbidden)
				return
			}
			// Cancel the upstream context on a later revocation. Do not append
			// an error envelope after SSE/download headers or bytes were sent.
			// ReverseProxy propagates cancellation and closes the current stream.
			if claims.UserType != "service" && options.ValidateAccess != nil && options.RecheckInterval > 0 {
				ctx, cancel := context.WithCancelCause(r.Context())
				defer cancel(nil)
				r = r.WithContext(ctx)
				timer := time.AfterFunc(options.RecheckInterval, func() { monitorHumanAccess(ctx, cancel, options, tokenStr, claims) })
				defer timer.Stop()
			}
			// 注入用户信息到请求头，透传给下游服务
			r.Header.Set(HeaderUserID, strconv.FormatInt(claims.UserId, 10))
			if claims.Mobile != "" {
				r.Header.Set(HeaderUserMobile, claims.Mobile)
			}
			if claims.UserType != "" {
				r.Header.Set(HeaderUserType, claims.UserType)
			}
			if len(claims.Roles) > 0 {
				r.Header.Set(HeaderRoles, strings.Join(claims.Roles, ","))
			}
			if claims.ClientID != "" {
				r.Header.Set(HeaderClientID, claims.ClientID)
			}
			if claims.TempleID > 0 {
				r.Header.Set(HeaderTempleID, strconv.FormatInt(claims.TempleID, 10))
			}
			if claims.TempleCode != "" {
				r.Header.Set(HeaderTempleCode, claims.TempleCode)
			}
			if claims.MasterID > 0 {
				r.Header.Set(HeaderMasterID, strconv.FormatInt(claims.MasterID, 10))
			}
			if catalogTranslation {
				r.Header.Set("X-Authz-Scope", claims.AuthzScope)
				r.Header.Set("X-User-Permissions", strings.Join(claims.Permissions, ","))
			}
			next.ServeHTTP(w, r)
		})
	}
}

func growthRoleAllowed(path string, c *common.CustomClaims) bool {
	if strings.HasPrefix(path, "/api/v1/payments/growth/admin/") {
		return c.UserType == "admin" && c.HasRole("platform_super")
	}
	if strings.HasPrefix(path, "/api/v1/payments/growth/provider/") {
		return c.UserType == "admin" && ((c.HasRole("master") && c.MasterID > 0) || (c.HasTempleRole() && c.TempleID > 0 && c.TempleCode != ""))
	}
	return c.UserType == "user" && c.HasRole("customer")
}

// monitorHumanAccess is request-scoped. A completed request cancels the context,
// stopping the timer without an additional query. Both credential revocation and
// an unavailable authority fail closed for an established long-running request.
func monitorHumanAccess(ctx context.Context, cancel context.CancelCauseFunc, options AuthOptions, token string, claims *common.CustomClaims) {
	timer := time.NewTicker(options.RecheckInterval)
	defer timer.Stop()
	for ctx.Err() == nil {
		// A three-second production cadence plus this two-second total
		// authority deadline bounds cancellation to five seconds.
		checkCtx, stopCheck := context.WithTimeout(ctx, 2*time.Second)
		err := options.ValidateAccess(checkCtx, token, claims)
		if err == nil {
			for _, check := range options.SessionChecks {
				if err = check(checkCtx, claims); err != nil {
					break
				}
			}
		}
		stopCheck()
		if err != nil {
			cancel(err)
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
	}
}
