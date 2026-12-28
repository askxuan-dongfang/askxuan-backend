package handler

import (
	"encoding/json"
	"github.com/askxuan/common"
	"github.com/askxuan/common/middleware"

	"github.com/askxuan/payment-service/internal/cashier"
	"github.com/askxuan/payment-service/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"

	"net/http"
	"strconv"
	"strings"
)

func cashError(w http.ResponseWriter, e error) {
	if _, ok := e.(*common.BizError); !ok {
		logx.Error("cashier request failed")
		e = common.ErrSystem
	}
	common.JsonError(w, e)
}
func registerCashier(server *rest.Server, s *svc.ServiceContext) {
	server.AddRoute(rest.Route{Method: http.MethodGet, Path: "/api/v1/payments/diy-benefits", Handler: func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var ids []int64
		if raw := r.URL.Query().Get("materials"); raw != "" {
			if len(raw) > 1220 {
				common.JsonError(w, common.ErrParam)
				return
			}
			for _, part := range strings.Split(raw, ",") {
				id, err := strconv.ParseInt(part, 10, 64)
				if err != nil || id < 1 || len(ids) >= 61 {
					common.JsonError(w, common.ErrParam)
					return
				}
				ids = append(ids, id)
			}
		}
		info, err := s.Cashier.DIYBenefits(r.Context(), ids)
		if err != nil {
			cashError(w, err)
			return
		}
		common.Ok(w, info)
	}})
	auth := &middleware.AuthConfig{Secret: s.Config.Auth.AccessSecret}
	role := &middleware.AdminAuthConfig{AllowedRoles: []string{"customer"}}
	add := func(method, path string, fn http.HandlerFunc) {
		server.AddRoute(rest.Route{Method: method, Path: "/api/v1/payments/" + path, Handler: auth.AuthFunc(func(w http.ResponseWriter, r *http.Request) {
			if !growthIdentity(r, "customer") {
				common.JsonError(w, common.ErrRoleForbidden)
				return
			}
			role.AdminAuthFunc(fn)(w, r)
		})})
	}
	user := func(r *http.Request) string { return strconv.FormatInt(middleware.UserIDFromCtx(r.Context()), 10) }
	decode := func(w http.ResponseWriter, r *http.Request, v any) bool {
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(v) != nil {
			common.JsonError(w, common.ErrParam)
			return false
		}
		return true
	}
	add("GET", "simulated-rewards", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		page, design := 1, int64(0)
		var err error
		if raw := q.Get("page"); raw != "" {
			page, err = strconv.Atoi(raw)
		}
		if raw := q.Get("designId"); raw != "" && err == nil {
			design, err = strconv.ParseInt(raw, 10, 64)
		}
		if err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		history, err := s.Cashier.SimulationHistory(r.Context(), user(r), q.Get("kind"), design, page)
		if err != nil {
			cashError(w, err)
			return
		}
		w.Header().Set("Cache-Control", "private, no-store")
		common.Ok(w, history)
	})
	add("GET", "garden", func(w http.ResponseWriter, r *http.Request) {
		result, err := s.Cashier.Garden(r.Context(), user(r))
		if err != nil {
			cashError(w, err)
			return
		}
		common.Ok(w, result)
	})
	add("GET", "garden/hall", func(w http.ResponseWriter, r *http.Request) {
		site, err := strconv.Atoi(r.URL.Query().Get("site"))
		if err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		result, err := s.Cashier.GardenHall(r.Context(), user(r), site)
		if err != nil {
			cashError(w, err)
			return
		}
		common.Ok(w, result)
	})
	add("POST", "garden/visit", func(w http.ResponseWriter, r *http.Request) {
		var input cashier.GardenVisit
		if !decode(w, r, &input) {
			return
		}
		result, err := s.Cashier.GardenVisit(r.Context(), user(r), input)
		if err != nil {
			cashError(w, err)
			return
		}
		common.Ok(w, result)
	})
	add("POST", "garden/orders", func(w http.ResponseWriter, r *http.Request) {
		var input cashier.GardenRequest
		if !decode(w, r, &input) {
			return
		}
		no, err := s.Cashier.CreateGarden(r.Context(), user(r), input)
		if err != nil {
			cashError(w, err)
			return
		}
		common.Ok(w, map[string]string{"orderNo": no})
	})
	add("POST", "garden/orders/action", func(w http.ResponseWriter, r *http.Request) {
		var input cashier.GardenRequest
		if !decode(w, r, &input) {
			return
		}
		if err := s.Cashier.ChangeGarden(r.Context(), user(r), input); err != nil {
			cashError(w, err)
			return
		}
		common.Ok(w, map[string]string{"orderNo": input.OrderNo})
	})
	add("GET", "checkout", func(w http.ResponseWriter, r *http.Request) {
		q, e := s.Cashier.Quote(r.Context(), user(r), cashier.OrderRequest{OrderType: r.URL.Query().Get("orderType"), OrderNo: r.URL.Query().Get("orderNo")})
		if e != nil {
			cashError(w, e)
			return
		}
		common.Ok(w, q)
	})

	add("POST", "checkout/quote", func(w http.ResponseWriter, r *http.Request) {
		var req cashier.OrderRequest
		if !decode(w, r, &req) {
			return
		}
		q, e := s.Cashier.GrowthQuote(r.Context(), user(r), req)
		if e != nil {
			cashError(w, e)
			return
		}
		common.Ok(w, q)
	})
	add("POST", "checkout/reserve", func(w http.ResponseWriter, r *http.Request) {
		var req cashier.OrderRequest
		if !decode(w, r, &req) {
			return
		}
		q, e := s.Cashier.Reserve(r.Context(), user(r), req)
		if e != nil {
			cashError(w, e)
			return
		}
		common.Ok(w, q)
	})
	add("POST", "checkout", func(w http.ResponseWriter, r *http.Request) {
		var req cashier.OrderRequest
		if !decode(w, r, &req) {
			return
		}
		p, e := s.Cashier.Checkout(r.Context(), user(r), req)
		if e != nil {
			cashError(w, e)
			return
		}
		common.Ok(w, p)
	})
	add("POST", "checkout/status", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			PaymentNo string `json:"paymentNo"`
			Cancel    bool   `json:"cancel"`
		}
		if !decode(w, r, &req) {
			return
		}
		result, err := s.Cashier.CheckoutStatus(r.Context(), user(r), req.PaymentNo, req.Cancel)
		if err != nil {
			cashError(w, err)
			return
		}
		common.Ok(w, result)
	})
}
