package handler

import (
	"net/http"

	"github.com/askxuan/common"
	"github.com/askxuan/common/middleware"
	"github.com/askxuan/payment-service/internal/logic"
	"github.com/askxuan/payment-service/internal/svc"
	"github.com/askxuan/payment-service/internal/types"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// RegisterHandlers 注册 payment 服务路由
func RegisterHandlers(server *rest.Server, svcCtx *svc.ServiceContext) {
	server.Use(middleware.CorsFunc)
	registerWallet(server, svcCtx)
	registerCashier(server, svcCtx)
	registerGrowth(server, svcCtx)
	registerPoints(server, svcCtx)
	registerReportPayment(server, svcCtx)
	authCfg := &middleware.AuthConfig{Secret: svcCtx.Config.Auth.AccessSecret}

	// ===== C端路由 =====
	server.AddRoutes(rest.WithMiddleware(authCfg.CustomerFunc, []rest.Route{
		{Method: http.MethodPost, Path: "/api/v1/payments", Handler: paymentCreateHandler(svcCtx)},
		{Method: http.MethodGet, Path: "/api/v1/payments/:id", Handler: paymentQueryHandler(svcCtx)},
	}...))

	server.AddRoute(rest.Route{Method: http.MethodPost, Path: "/api/v1/payments/callback/stripe", Handler: stripeCallback(svcCtx)})
	registerReconciliation(server, svcCtx)
	// ===== 退款路由（服务侧 JWT 鉴权 + 网关层 JWT 校验，纵深防御） =====
	server.AddRoutes([]rest.Route{
		{Method: http.MethodPost, Path: "/api/v1/payments/refund", Handler: authCfg.AuthFunc((&middleware.AdminAuthConfig{AllowedRoles: []string{"platform_super"}}).AdminAuthFunc(refundHandler(svcCtx)))},
	}, rest.WithJwt(svcCtx.Config.Auth.AccessSecret))
}

func paymentCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PaymentCreateReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		resp, err := logic.NewPaymentCreateLogic(r.Context(), svcCtx).Create(&req)
		if err != nil {
			cashError(w, err)
		} else {
			common.Ok(w, resp)
		}
	}
}

func paymentQueryHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PaymentQueryReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		resp, err := logic.NewPaymentQueryLogic(r.Context(), svcCtx).Query(&req)
		if err != nil {
			common.JsonError(w, err)
		} else {
			common.Ok(w, resp)
		}
	}
}

func refundHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RefundReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		resp, err := logic.NewRefundLogic(r.Context(), svcCtx).Refund(&req)
		if err != nil {
			common.JsonError(w, err)
		} else {
			common.Ok(w, resp)
		}
	}
}
