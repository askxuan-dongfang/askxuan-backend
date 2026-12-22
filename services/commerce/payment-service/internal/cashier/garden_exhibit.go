package cashier

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/askxuan/common"
	"github.com/askxuan/payment-service/internal/balance"
	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// Existing mock orders stay in their original ledger, even if the site later
// accepts cards. The operator explicitly selects the permitted garden SKUs.
func (s *Store) gardenMode() string {
	if s.Mock && s.Stripe == nil {
		return "mock"
	}
	if s.Mock || s.Stripe == nil || len(s.Stripe.GardenSKUs) == 0 {
		return ""
	}
	if s.Stripe.Live {
		return "stripe_live"
	}
	return "stripe_test"
}

func (s *Store) gardenCatalog() []GardenProduct {
	policy, err := readGardenPolicy()
	if err != nil {
		return nil
	}
	return policy.catalog(s)
}
func (c *Stripe) gardenEligible(ctx context.Context, q querySession, no string) (bool, error) {
	if len(c.GardenSKUs) == 0 {
		return false, nil
	}
	var entry struct {
		SKU  string `db:"sku"`
		Mode string `db:"mode"`
	}
	err := q.QueryRowCtx(ctx, &entry, `SELECT o.sku,e.mode FROM garden_order o JOIN garden_exhibit e ON e.order_no=o.order_no
 WHERE o.order_no=? AND o.site>=21 AND o.status='pending'`, no)
	if errors.Is(err, sqlx.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return entry.Mode == (&Store{Stripe: c}).gardenMode() && slices.Contains(c.GardenSKUs, entry.SKU), nil
}

// Only presentation fields leave the owner's receipt. Identifiers, dates,
// prices, accounts and billing data are not part of the public inscription.
type Inscription struct {
	By      string `json:"by,omitempty"`
	Caption string `json:"caption,omitempty"`
	Subject string `json:"subject,omitempty"`
	Name    string `json:"name,omitempty"`
}
type GardenDisplay struct {
	ID       string      `json:"id" db:"public_id"`
	Site     int         `json:"site" db:"site"`
	Hall     int         `json:"hall" db:"hall"`
	SKU      string      `json:"sku" db:"sku"`
	Title    string      `json:"title" db:"title"`
	Category string      `json:"category" db:"category"`
	Paid     int64       `json:"paid" db:"paid"`
	Expires  int64       `json:"expires" db:"expires"`
	Mine     bool        `json:"mine" db:"mine"`
	Incense  int64       `json:"incense" db:"incense"`
	Raw      string      `json:"-" db:"details"`
	Details  Inscription `json:"details" db:"-"`
}
type GardenVisit struct {
	ID     string `json:"id"`
	Action string `json:"action"`
}
type GardenCourtyard struct {
	Now      int64           `json:"now"`
	Displays []GardenDisplay `json:"displays"`
}

const displayFields = `SELECT e.public_id,o.site,o.hall,o.sku,o.title,o.category,UNIX_TIMESTAMP(o.paid_at) paid,
 COALESCE(UNIX_TIMESTAMP(o.valid_until),0) expires, o.user_id=? AS mine,
 (SELECT COUNT(*) FROM garden_incense i WHERE i.order_no=o.order_no) incense, o.details
 FROM garden_exhibit e JOIN garden_order o ON o.order_no=e.order_no AND e.site=o.site
 WHERE e.mode=? AND o.status='paid' AND (o.valid_until IS NULL OR o.valid_until>NOW()) `

func (s *Store) GardenHall(ctx context.Context, user string, site int) (GardenCourtyard, error) {
	result := GardenCourtyard{Displays: []GardenDisplay{}}
	policy, err := readGardenPolicy()
	if err != nil {
		return result, err
	}
	if !slices.ContainsFunc(policy.Slots, func(slot GardenSlot) bool { return slot.Site == site && slot.Enabled }) {
		return result, common.ErrParam
	}
	mode := s.gardenMode()
	if mode == "" {
		return result, balance.ErrUnavailable
	}
	// Paid bells are transient events. An old bell must never sound on re-entry.
	err = s.DB.QueryRowsPartialCtx(ctx, &result.Displays, displayFields+`
 AND e.site=? AND e.visibility='public' AND (o.category<>'bell' OR o.paid_at>=NOW()-INTERVAL 90 SECOND)
 ORDER BY o.paid_at DESC,o.id DESC`, user, mode, site)
	if err != nil {
		return result, err
	}
	for i := range result.Displays {
		row := &result.Displays[i]
		if err = json.Unmarshal([]byte(row.Raw), &row.Details); err != nil {
			return result, err
		}
		row.Raw = ""
	}
	result.Now = time.Now().Unix()
	return result, nil
}

// One flower of incense per visitor and calendar day at the memorial.
func (s *Store) GardenVisit(ctx context.Context, user string, in GardenVisit) (GardenDisplay, error) {
	var row GardenDisplay
	if _, err := uuid.Parse(in.ID); err != nil || (in.Action != "visit" && in.Action != "incense") {
		return row, common.ErrParam
	}
	mode := s.gardenMode()
	if mode == "" {
		return row, balance.ErrUnavailable
	}
	err := s.DB.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		var key struct {
			No   string `db:"order_no"`
			Site int    `db:"site"`
		}
		err := tx.QueryRowCtx(ctx, &key, `SELECT o.order_no,o.site FROM garden_exhibit e JOIN garden_order o ON o.order_no=e.order_no
   WHERE e.public_id=? AND e.mode=? AND e.visibility IN ('public','link') AND o.category='memory'
   AND o.status='paid' AND o.valid_until>NOW() FOR SHARE`, in.ID, mode)
		if errors.Is(err, sqlx.ErrNotFound) {
			return common.NewBizError(40402, "该牌位已撤回或到期")
		}
		if err != nil {
			return err
		}
		if in.Action == "incense" {
			policy, e := readGardenPolicy()
			if e != nil {
				return e
			}
			mins, e := policy.offset(key.Site)
			if e != nil {
				return e
			}
			if _, err = tx.ExecCtx(ctx, `INSERT INTO garden_incense(order_no,visitor,visited_on)
     VALUES(?,?,DATE(UTC_TIMESTAMP()+INTERVAL ? MINUTE)) ON DUPLICATE KEY UPDATE visited_on=visited_on`, key.No, user, mins); err != nil {
				return err
			}
		}
		if err = tx.QueryRowPartialCtx(ctx, &row, displayFields+" AND e.public_id=? AND e.visibility IN ('public','link')", user, mode, in.ID); err != nil {
			return err
		}
		if err = json.Unmarshal([]byte(row.Raw), &row.Details); err != nil {
			return err
		}
		row.Raw = ""
		return nil
	})
	return row, err
}

func (s *Store) changeExhibit(ctx context.Context, user string, r GardenRequest) error {
	var set string
	var args []any
	switch r.Action {
	case "hide", "publish", "link":
		// Rotation makes a withdrawn link unusable even after later re-sharing.
		set = "e.public_id=?, e.visibility=?"
		args = []any{uuid.NewString(), map[string]string{"hide": "private", "publish": "public", "link": "link"}[r.Action]}
	case "remind", "silence":
		set = "e.reminders=?"
		args = []any{r.Action == "remind"}
	default:
		return common.ErrParam
	}
	query := `UPDATE garden_exhibit e JOIN garden_order o ON o.order_no=e.order_no SET ` + set +
		` WHERE o.order_no=? AND o.user_id=? AND e.mode=? AND o.status='paid' AND o.valid_until>NOW() AND o.site>=21`
	if r.Action == "remind" || r.Action == "silence" {
		query += " AND o.category='memory' AND COALESCE(o.details->>'$.died','')<>''"
	} else if r.Action == "link" {
		query += " AND o.category='memory'"
	} else {
		query += " AND o.category IN ('lamp','lantern','offering','memory','incense')"
	}
	result, err := s.DB.ExecCtx(ctx, query, append(args, r.OrderNo, user, s.gardenMode())...)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return balance.ErrConflict
	}
	return nil
}

func (s *Store) checkGardenMock(ctx context.Context, q querySession, no string) error {
	if s.gardenMode() != "mock" {
		return balance.ErrUnavailable
	}
	var n int64
	if err := q.QueryRowCtx(ctx, &n, `SELECT COUNT(*) FROM garden_exhibit WHERE order_no=? AND mode<>'mock'`, no); err != nil {
		return err
	}
	if n != 0 {
		return balance.ErrUnavailable
	}
	return nil
}
