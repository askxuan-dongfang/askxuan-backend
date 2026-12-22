package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/askxuan/common"
	"github.com/askxuan/common/middleware"
	"github.com/askxuan/payment-service/internal/cashier"
	"github.com/askxuan/payment-service/internal/svc"
	"github.com/zeromicro/go-zero/rest"
)

func stripeCallback(s *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.Cashier.Stripe == nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024*1024))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		err = s.Cashier.StripeEvent(r.Context(), raw, r.Header.Get("Stripe-Signature"))
		switch {
		case errors.Is(err, cashier.ErrStripeSignature):
			w.WriteHeader(http.StatusBadRequest)
		case err != nil:
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			w.WriteHeader(http.StatusOK)
		}
	}
}

func registerReconciliation(server *rest.Server, s *svc.ServiceContext) {
	auth := &middleware.AuthConfig{Secret: s.Config.Auth.AccessSecret}
	admin := &middleware.AdminAuthConfig{AllowedRoles: []string{"platform_super"}}
	const path = "/api/v1/payments/reconciliation"
	server.AddRoute(rest.Route{Method: http.MethodGet, Path: path, Handler: auth.AuthFunc(admin.AdminAuthFunc(func(w http.ResponseWriter, r *http.Request) {
		if q := r.URL.Query(); q.Get("view") == "shifang" {
			page, pe := strconv.Atoi(q.Get("page"))
			site, se := strconv.Atoi(q.Get("site"))
			days, de := strconv.Atoi(q.Get("days"))
			if pe != nil || se != nil || de != nil {
				common.JsonError(w, common.ErrParam)
				return
			}
			result, err := s.Cashier.GardenLedger(r.Context(), page, site, days, q.Get("state"), q.Get("category"), q.Get("no"))
			if err != nil {
				cashError(w, err)
				return
			}
			w.Header().Set("Cache-Control", "no-store")
			common.Ok(w, result)
			return
		}
		type row struct {
			OrderType string `db:"order_type" json:"orderType"`
			No        string `db:"payment_no" json:"paymentNo"`
			Order     string `db:"order_no" json:"orderNo"`
			Channel   string `db:"channel" json:"channel"`
			Live      bool   `db:"live_mode" json:"live"`
			Cents     int64  `db:"cents" json:"amountCents"`
			Status    string `db:"status" json:"status"`
			Refund    string `db:"refund_status" json:"refundStatus"`
			Refunded  int64  `db:"refunded_cents" json:"refundedCents"`
			Dispute   string `db:"dispute_status" json:"dispute"`
			Checked   string `db:"checked" json:"checkedAt"`
			Created   string `db:"created" json:"createdAt"`
		}
		page, err := strconv.Atoi(r.URL.Query().Get("page"))
		no := strings.TrimSpace(r.URL.Query().Get("no"))
		if err != nil || page < 1 || page > 100000 || len(no) > 64 {
			common.JsonError(w, common.ErrParam)
			return
		}
		rows := []row{}
		err = s.DB.QueryRowsCtx(r.Context(), &rows, `SELECT p.payment_no,p.order_type,p.order_no,p.channel,COALESCE(c.live_mode,0) live_mode,
   CAST(ROUND(p.amount*100) AS SIGNED) cents,p.status,COALESCE((SELECT status FROM refund WHERE payment_id=p.id ORDER BY id DESC LIMIT 1),'') refund_status,
   COALESCE((SELECT SUM(CAST(r.amount*100 AS SIGNED)) FROM refund r WHERE r.payment_id=p.id AND r.status='success'),0) refunded_cents,
   COALESCE(c.dispute_status,'') dispute_status,COALESCE(DATE_FORMAT(c.checked_at,'%Y-%m-%d %H:%i:%s'),'') checked,DATE_FORMAT(p.create_time,'%Y-%m-%d %H:%i:%s') created
   FROM payment p LEFT JOIN stripe_checkout c ON p.id=c.payment_id WHERE p.channel IN ('stripe','mock') AND (?='' OR p.payment_no=? OR p.order_no=?) ORDER BY p.id DESC LIMIT 21 OFFSET ?`, no, no, no, (page-1)*20)
		if err != nil {
			cashError(w, err)
			return
		}
		common.Ok(w, map[string]any{"items": rows[:min(len(rows), 20)], "hasMore": len(rows) > 20})
	}))})
	server.AddRoute(rest.Route{Method: http.MethodPost, Path: path, Handler: auth.AuthFunc(admin.AdminAuthFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("view") == "shifang" {
			var input cashier.GardenAdminAction
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&input) != nil {
				common.JsonError(w, common.ErrParam)
				return
			}
			if err := s.Cashier.ManageGarden(r.Context(), input); err != nil {
				cashError(w, err)
				return
			}
			common.Ok(w, map[string]bool{"accepted": true})
			return
		}
		var body struct {
			No string `json:"paymentNo"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body) != nil || body.No == "" {
			common.JsonError(w, common.ErrParam)
			return
		}
		if err := s.Cashier.Recheck(r.Context(), body.No); err != nil {
			cashError(w, err)
			return
		}
		common.Ok(w, map[string]bool{"checked": true})
	}))})
}
