package cashier

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/askxuan/common"
	"github.com/askxuan/payment-service/internal/balance"
	"github.com/askxuan/payment-service/internal/model"
	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// The platform, not a visitor, defines the item and its price in CNY fen.
type GardenProduct struct {
	SKU      string `json:"sku"`
	Title    string `json:"title"`
	Category string `json:"category"`
	Cents    int64  `json:"amountCents"`
	Days     int    `json:"days"`
}

const gardenBrand = "问玄·十方"

var gardenProducts = []GardenProduct{
	{"support_3", "支持" + gardenBrand + " · 三元", "support", 300, 0},
	{"support_10", "支持" + gardenBrand + " · 十元", "support", 1000, 0},
	{"support_30", "支持" + gardenBrand + " · 三十元", "support", 3000, 0},
	{"fruit", "鲜果", "offering", 199, 7},
	{"flowers", "鲜花", "offering", 199, 7},
	{"tea", "清茶", "offering", 99, 7},
	{"lamp_month", "长明灯 · 30 天", "lamp", 499, 30},
	{"lamp_year", "长明灯 · 1 年", "lamp", 2999, 365},
	{"golden", "金灯笼", "lantern", 299, 90},
	{"incense", "高香", "incense", 99, 1},
	{"bell", "祈福钟", "bell", 99, 0},
	{"memory_year", "追思牌位 · 1 年", "memory", 1999, 365},
	{"memory_decade", "追思牌位 · 10 年", "memory", 9900, 3650},
	{"han", "织锦汉服", "outfit", 299, 0},
	{"kimono", "织锦和服", "outfit", 299, 0},
	{"hanbok", "织锦韩服", "outfit", 299, 0},
	{"thai", "织锦泰装", "outfit", 299, 0},
	{"aodai", "织锦奥黛", "outfit", 299, 0},
	{"sari", "织锦纱丽", "outfit", 299, 0},
	{"kebaya", "织锦可峇雅", "outfit", 299, 0},
	{"rosewood", "紫檀佛珠", "beads", 199, 0},
	{"rudraksha", "金刚菩提佛珠", "beads", 199, 0},
	{"bronze", "铜木鱼", "wood", 199, 0},
}

type GardenDetails struct {
	Visibility string `json:"visibility,omitempty"`
	Remind     bool   `json:"remind,omitempty"`
	Caption    string `json:"caption,omitempty"`
	By         string `json:"by,omitempty"`
	Subject    string `json:"subject,omitempty"`
	Name       string `json:"name,omitempty"`
	Born       string `json:"born,omitempty"`
	Died       string `json:"died,omitempty"`
}
type GardenRequest struct {
	Version   int64         `json:"version"`
	RequestID string        `json:"requestId"`
	SKU       string        `json:"sku"`
	Site      int           `json:"site"`
	Hall      int           `json:"hall"`
	Details   GardenDetails `json:"details"`
	OrderNo   string        `json:"orderNo"`
	Action    string        `json:"action"`
}
type GardenOrder struct {
	PublicID    string        `db:"public_id" json:"publicId,omitempty"`
	Visibility  string        `db:"visibility" json:"visibility"`
	Reminders   bool          `db:"reminders" json:"reminders"`
	Mode        string        `db:"mode" json:"mode"`
	Incense     int64         `db:"incense" json:"incense"`
	No          string        `db:"order_no" json:"orderNo"`
	SKU         string        `db:"sku" json:"sku"`
	Title       string        `db:"title" json:"title"`
	Category    string        `db:"category" json:"category"`
	Site        int           `db:"site" json:"site"`
	Hall        int           `db:"hall" json:"hall"`
	Cents       int64         `db:"amount_cents" json:"amountCents"`
	Status      string        `db:"state" json:"status"`
	Created     int64         `db:"created" json:"created"`
	Paid        int64         `db:"paid" json:"paid"`
	Expires     int64         `db:"expires" json:"expires"`
	Equipped    bool          `db:"equipped" json:"equipped"`
	DetailsJSON string        `db:"details" json:"-"`
	Details     GardenDetails `db:"-" json:"details"`
}

func (s *Store) Garden(ctx context.Context, user string) (map[string]any, error) {
	mode := s.gardenMode()
	if mode == "" {
		return nil, balance.ErrUnavailable
	}
	rows := []GardenOrder{}
	err := s.DB.QueryRowsPartialCtx(ctx, &rows, `SELECT o.order_no,o.sku,o.title,o.category,o.site,o.hall,o.amount_cents,o.details,o.equipped,
 COALESCE(e.public_id,'') public_id,COALESCE(e.visibility,'private') visibility,COALESCE(e.reminders,0) reminders,COALESCE(e.mode,'mock') mode,
 (SELECT COUNT(*) FROM garden_incense i WHERE i.order_no=o.order_no) incense,
 IF(status='paid' AND valid_until<=NOW(),'expired',status) state,
 UNIX_TIMESTAMP(created_at) created,COALESCE(UNIX_TIMESTAMP(paid_at),0) paid,COALESCE(UNIX_TIMESTAMP(valid_until),0) expires
 FROM garden_order o LEFT JOIN garden_exhibit e ON e.order_no=o.order_no WHERE o.user_id=? ORDER BY o.id DESC`, user)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		// Show the current name for platform support without rewriting the original order.
		if rows[i].Category == "support" {
			for _, item := range gardenProducts {
				if item.SKU == rows[i].SKU && item.Cents == rows[i].Cents {
					rows[i].Title = item.Title
					break
				}
			}
		}
		if err = json.Unmarshal([]byte(rows[i].DetailsJSON), &rows[i].Details); err != nil {
			return nil, err
		}
	}
	channel := "mock"
	if s.Stripe != nil {
		channel = "stripe"
	}
	policy, e := readGardenPolicy()
	if e != nil {
		return nil, e
	}
	limits := map[string][]string{}
	for _, offer := range policy.Products {
		if len(offer.Venues) > 0 {
			limits[offer.SKU] = offer.Venues
		}
	}
	return map[string]any{"currency": "CNY", "channel": channel, "mode": mode, "products": policy.catalog(s), "version": policy.Version, "limits": limits, "orders": rows}, nil
}

func (s *Store) CreateGarden(ctx context.Context, user string, r GardenRequest) (string, error) {
	mode := s.gardenMode()
	if mode == "" {
		return "", balance.ErrUnavailable
	}
	policy, e := readGardenPolicy()
	if e != nil {
		return "", e
	}
	if policy.Version > 1 && policy.Version != r.Version {
		return "", common.NewBizError(40912, "目录已更新，请刷新后重新确认价格")
	}
	var item GardenProduct
	for _, p := range policy.catalog(s) {
		if p.SKU == r.SKU {
			item = p
			break
		}
	}
	if _, err := uuid.Parse(r.RequestID); err != nil || item.SKU == "" || !policy.allows(r) {
		return "", common.ErrParam
	}
	d := r.Details
	visibility := d.Visibility
	if visibility == "" {
		visibility = "private"
	}
	switch visibility {
	case "private":
	case "link":
		if item.Category != "memory" {
			return "", common.ErrParam
		}
	case "public":
		switch item.Category {
		case "lamp", "lantern", "incense", "offering", "bell", "memory":
		default:
			return "", common.ErrParam
		}
	default:
		return "", common.ErrParam
	}
	if d.Remind && (item.Category != "memory" || d.Died == "") {
		return "", common.ErrParam
	}
	d.Name = strings.TrimSpace(d.Name)
	d.By = strings.TrimSpace(d.By)
	d.Caption = strings.TrimSpace(d.Caption)
	if utf8.RuneCountInString(d.Name) > 32 || utf8.RuneCountInString(d.Caption) > 120 || utf8.RuneCountInString(d.By) > 24 {
		return "", common.ErrParam
	}
	if item.Category == "memory" {
		if d.Name == "" || (d.Subject != "person" && d.Subject != "pet") || (d.Born != "" && d.Died != "" && d.Born > d.Died) {
			return "", common.ErrParam
		}
		for _, date := range []string{d.Born, d.Died} {
			if date != "" {
				if _, e := time.Parse(time.DateOnly, date); e != nil {
					return "", common.ErrParam
				}
			}
		}
	} else if d.Subject != "" || d.Name != "" || d.Born != "" || d.Died != "" {
		return "", common.ErrParam
	}
	data, err := json.Marshal(d)
	if err != nil {
		return "", err
	}
	no := "WX" + strings.ReplaceAll(uuid.NewString(), "-", "")[:29]
	err = s.DB.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		if _, e := tx.ExecCtx(ctx, `INSERT INTO garden_order(order_no,user_id,request_id,site,hall,sku,title,category,amount_cents,days,details) VALUES(?,?,?,?,?,?,?,?,?,?,?)`, no, user, r.RequestID, r.Site, r.Hall, item.SKU, item.Title, item.Category, item.Cents, item.Days, string(data)); e != nil {
			return e
		}
		_, e := tx.ExecCtx(ctx, `INSERT INTO garden_exhibit(order_no,public_id,mode,site,visibility,reminders) VALUES(?,?,?,?,?,?)`, no, uuid.NewString(), mode, r.Site, visibility, d.Remind)
		return e
	})
	if err == nil {
		return no, nil
	}
	var conflict *mysql.MySQLError
	if !errors.As(err, &conflict) || conflict.Number != 1062 {
		return "", err
	}
	var existing struct {
		Mode    string `db:"mode"`
		No      string `db:"order_no"`
		SKU     string `db:"sku"`
		Site    int    `db:"site"`
		Hall    int    `db:"hall"`
		Details string `db:"details"`
	}
	err = s.DB.QueryRowCtx(ctx, &existing, `SELECT o.order_no,sku,o.site,hall,details,COALESCE(e.mode,'mock') mode FROM garden_order o LEFT JOIN garden_exhibit e ON e.order_no=o.order_no WHERE user_id=? AND request_id=?`, user, r.RequestID)
	if errors.Is(err, sqlx.ErrNotFound) {
		return "", common.NewBizError(40902, "已有此物品或待付订单，请查看"+gardenBrand+"的供奉记录")
	}
	if err != nil {
		return "", err
	}
	var saved GardenDetails
	if json.Unmarshal([]byte(existing.Details), &saved) != nil || existing.Mode != mode || existing.SKU != r.SKU || existing.Site != r.Site || existing.Hall != r.Hall || saved != d {
		return "", balance.ErrConflict
	}
	return existing.No, nil
}

func (s *Store) ChangeGarden(ctx context.Context, user string, r GardenRequest) error {
	if s.gardenMode() == "" {
		return balance.ErrUnavailable
	}
	if r.OrderNo == "" || len(r.OrderNo) > 32 {
		return common.ErrParam
	}
	switch r.Action {
	case "hide", "publish", "link", "remind", "silence":
		return s.changeExhibit(ctx, user, r)
	case "refund":
		if !s.Mock {
			return balance.ErrUnavailable
		}
		p, err := model.NewPaymentModel(s.DB).FindByIdempotencyKey(ctx, "garden_order:"+r.OrderNo)
		if errors.Is(err, sqlx.ErrNotFound) {
			return common.ErrForbidden
		}
		if err != nil {
			return err
		}
		if p.UserId != user || p.Channel != "mock" || p.OrderType != "garden_order" {
			return common.ErrForbidden
		}
		_, err = model.AtomicMockRefund(ctx, s.DB, p.Id, p.Amount, gardenBrand+"模拟退款")
		return err
	case "cancel", "failed":
		if !s.Mock && r.Action == "failed" {
			return common.ErrParam
		}
		next := "cancelled"
		if r.Action == "failed" {
			next = "failed"
		}
		result, err := s.DB.ExecCtx(ctx, `UPDATE garden_order o LEFT JOIN garden_exhibit e ON e.order_no=o.order_no SET o.status=?
      WHERE o.order_no=? AND o.user_id=? AND o.status='pending' AND COALESCE(e.mode,'mock')=?
       AND NOT EXISTS(SELECT 1 FROM payment p WHERE p.idempotency_key=CONCAT('garden_order:',o.order_no) AND p.status='pending')`, next, r.OrderNo, user, s.gardenMode())
		if err != nil {
			return err
		}
		if n, _ := result.RowsAffected(); n != 1 {
			return balance.ErrConflict
		}
		return nil
	case "equip", "remove":
		return s.DB.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
			var category string
			err := tx.QueryRowCtx(ctx, &category, `SELECT category FROM garden_order o LEFT JOIN garden_exhibit e ON e.order_no=o.order_no WHERE o.user_id=? AND o.order_no=? AND o.status='paid' AND category IN ('outfit','beads','wood') AND COALESCE(e.mode,'mock')=? FOR UPDATE`, user, r.OrderNo, s.gardenMode())
			if errors.Is(err, sqlx.ErrNotFound) {
				return common.ErrForbidden
			}
			if err != nil {
				return err
			}
			if r.Action == "remove" {
				_, err = tx.ExecCtx(ctx, "UPDATE garden_order SET equipped=0 WHERE user_id=? AND order_no=?", user, r.OrderNo)
			} else {
				_, err = tx.ExecCtx(ctx, "UPDATE garden_order SET equipped=(order_no=?) WHERE user_id=? AND category=? AND status='paid'", r.OrderNo, user, category)
			}
			return err
		})
	default:
		return common.ErrParam
	}
}
