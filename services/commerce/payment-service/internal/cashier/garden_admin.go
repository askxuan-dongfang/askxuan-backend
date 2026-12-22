package cashier

import (
	"context"
	"github.com/askxuan/common"
	"github.com/askxuan/payment-service/internal/balance"
	"strings"
)

// This projection deliberately excludes the author, dedications, recipients and private links.
type GardenOperation struct {
	No         string `db:"order_no" json:"no"`
	Title      string `db:"title" json:"title"`
	Site       int    `db:"site" json:"site"`
	Hall       int    `db:"hall" json:"hall"`
	Category   string `db:"category" json:"category"`
	State      string `db:"state" json:"state"`
	Cents      int64  `db:"amount_cents" json:"cents"`
	Created    string `db:"created" json:"created"`
	Expires    string `db:"expires" json:"expires"`
	Visibility string `db:"visibility" json:"visibility"`
	Mode       string `db:"mode" json:"mode"`
	Payment    string `db:"payment_no" json:"payment"`
	Refund     string `db:"refund_status" json:"refund"`
}
type gardenTotals struct {
	Mode     string `db:"mode" json:"mode"`
	Site     int    `db:"site" json:"site"`
	Hall     int    `db:"hall" json:"hall"`
	SKU      string `db:"sku" json:"sku"`
	Quantity int    `db:"quantity" json:"quantity"`
	Paid     int    `db:"paid" json:"paid"`
	Revenue  int64  `db:"revenue" json:"revenue"`
	Returned int64  `db:"returned" json:"returned"`
}

func (s *Store) GardenLedger(ctx context.Context, page, site, days int, state, category, no string) (map[string]any, error) {
	if page < 1 || page > 100000 || site < 0 || site > 999 || days < 0 || days > 3660 || len(no) > 64 || len(state) > 20 || len(category) > 24 {
		return nil, common.ErrParam
	}
	args := []any{site, site, category, category, days, days, no, no, no}
	scope := ` FROM garden_order o LEFT JOIN garden_exhibit e ON o.order_no=e.order_no
 LEFT JOIN payment p ON p.idempotency_key=CONCAT('garden_order:',o.order_no) AND p.order_type='garden_order'
 WHERE (?=0 OR o.site=?) AND (?='' OR o.category=?) AND (?=0 OR o.created_at>=NOW()-INTERVAL ? DAY)
 AND (?='' OR o.order_no=? OR p.payment_no=?) `
	switch state {
	case "exceptions":
		scope += " AND (o.status IN ('cancelled','refunded','failed') OR p.status IN ('failed','refunding','refunded','partially_refunded') OR EXISTS(SELECT 1 FROM refund WHERE payment_id=p.id))"
		state = ""
	case "benefits":
		scope += " AND o.status='paid' AND (o.valid_until IS NOT NULL OR o.category IN ('beads','wood','outfit'))"
		state = ""
	case "offerings":
		scope += " AND o.category IN ('offering','incense','lamp','lantern','bell')"
		state = ""
	}
	list := []GardenOperation{}
	err := s.DB.QueryRowsCtx(ctx, &list, `SELECT o.order_no,o.title,o.site,o.hall,o.category,o.amount_cents,
 IF(o.status='paid' AND o.valid_until<=NOW(),'expired',o.status) AS state,
 COALESCE(e.mode,'mock') AS mode,COALESCE(e.visibility,'private') AS visibility,
 COALESCE(p.payment_no,'') AS payment_no,COALESCE((SELECT status FROM refund WHERE payment_id=p.id ORDER BY id DESC LIMIT 1),'') AS refund_status,
 DATE_FORMAT(o.created_at,'%Y-%m-%d %H:%i') AS created,COALESCE(DATE_FORMAT(o.valid_until,'%Y-%m-%d %H:%i'),'') AS expires`+scope+
		` AND (?='' OR IF(o.status='paid' AND o.valid_until<=NOW(),'expired',o.status)=?)
 ORDER BY o.id DESC LIMIT 31 OFFSET ?`, append(args, state, state, (page-1)*30)...)
	if err != nil {
		return nil, err
	}
	totals := []gardenTotals{}
	err = s.DB.QueryRowsCtx(ctx, &totals, `SELECT COALESCE(e.mode,'mock') AS mode,o.site,o.hall,o.sku,COUNT(*) AS quantity,
 SUM(o.paid_at IS NOT NULL) AS paid,SUM(IF(o.paid_at IS NOT NULL,o.amount_cents,0)) AS revenue,
 SUM(COALESCE((SELECT SUM(CAST(ROUND(amount*100) AS SIGNED)) FROM refund WHERE payment_id=p.id AND status='success'),0)) AS returned`+scope+
		` GROUP BY COALESCE(e.mode,'mock'),o.site,o.hall,o.sku ORDER BY revenue DESC`, args...)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": list[:min(30, len(list))], "more": len(list) > 30, "totals": totals, "mode": s.gardenMode()}, nil
}

type GardenAdminAction struct {
	No     string `json:"no"`
	Action string `json:"action"`
	Reason string `json:"reason"`
	Days   int    `json:"days"`
	Cents  int64  `json:"cents"`
}

func (s *Store) ManageGarden(ctx context.Context, in GardenAdminAction) error {
	if in.No == "" || len(in.No) > 32 || len(strings.TrimSpace(in.Reason)) == 0 || len([]rune(in.Reason)) > 150 {
		return common.ErrParam
	}
	var entry struct {
		Owner   string `db:"user_id"`
		Mode    string `db:"mode"`
		Payment string `db:"payment_no"`
		Cents   int64  `db:"amount_cents"`
	}
	err := s.DB.QueryRowCtx(ctx, &entry, `SELECT o.user_id,COALESCE(e.mode,'mock') AS mode,o.amount_cents,COALESCE(p.payment_no,'') AS payment_no
 FROM garden_order o LEFT JOIN garden_exhibit e ON e.order_no=o.order_no
 LEFT JOIN payment p ON p.idempotency_key=CONCAT('garden_order:',o.order_no) AND p.order_type='garden_order'
 WHERE o.order_no=? AND o.status='paid'`, in.No)
	if err != nil || entry.Mode != s.gardenMode() || entry.Cents != in.Cents {
		return balance.ErrConflict
	}
	switch in.Action {
	case "refund":
		if entry.Payment == "" {
			return balance.ErrConflict
		}
		if entry.Mode == "mock" {
			return s.ChangeGarden(ctx, entry.Owner, GardenRequest{Action: "refund", OrderNo: in.No})
		}
		_, err = s.QueueRefund(ctx, entry.Payment, float64(entry.Cents)/100, in.Reason)
		return err
	case "extend":
		if in.Days < 1 || in.Days > 365 {
			return common.ErrParam
		}
		// An expired order is not reinstated, and an adjustment cannot make any private item public.
		result, err := s.DB.ExecCtx(ctx, `UPDATE garden_order o JOIN payment p ON p.idempotency_key=CONCAT('garden_order:',o.order_no)
      SET o.valid_until=DATE_ADD(o.valid_until,INTERVAL ? DAY)
      WHERE o.order_no=? AND o.status='paid' AND o.valid_until>NOW() AND p.status='success'
      AND NOT EXISTS(SELECT 1 FROM refund r WHERE r.payment_id=p.id AND r.status IN ('pending','processing','success'))`, in.Days, in.No)
		if err != nil {
			return err
		}
		if n, _ := result.RowsAffected(); n != 1 {
			return balance.ErrConflict
		}
		return nil
	case "hide":
		return s.ChangeGarden(ctx, entry.Owner, GardenRequest{Action: "hide", OrderNo: in.No})
	default:
		return common.ErrParam
	}
}
